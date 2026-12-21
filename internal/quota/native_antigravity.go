// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/discovery"
)

// agyCatalogEntries supplies the catalog rows a usage group is mapped onto.
// Tests replace it; production reads the effective catalog.
var agyCatalogEntries = func() []catalog.Entry { return catalog.Load().Entries() }

// agyFirstPartyProvider is the catalog provider of Antigravity's own models.
// The "3p" (third-party) usage group covers every other provider's rows.
const agyFirstPartyProvider = "google"

type agyBucket struct {
	id        string
	used      float64
	resetUnix int64
	models    []string // nil with empty prefixes: the group maps to no catalog row, so the pool covers the harness
	prefixes  []string
}

func parseAntigravityUsage(s Snapshot, data []byte) (Snapshot, error) {
	s.Harness = "antigravity"
	payload, err := discovery.AntigravityJSON(data)
	if err != nil {
		return s, fmt.Errorf("antigravity usage: %w", err)
	}
	var env struct {
		Status  string `json:"status"`
		Command struct {
			Name string `json:"name"`
			Data struct {
				Groups []struct {
					Name    string `json:"name"`
					Buckets []struct {
						ID                string   `json:"id"`
						Window            string   `json:"window"`
						RemainingFraction *float64 `json:"remaining_fraction"`
						ResetTime         string   `json:"reset_time"`
					} `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		return s, fmt.Errorf("antigravity usage: %w", err)
	}
	if env.Status != "SUCCESS" || env.Command.Name != "usage" {
		return s, errors.New("antigravity usage: invalid usage envelope")
	}
	entries := agyCatalogEntries()
	var parsed []agyBucket
	hasReset := false
	seen := map[string]bool{}
	for _, g := range env.Command.Data.Groups {
		models, prefixes := agyGroupModels(g.Name, s.Harness, entries)
		for _, b := range g.Buckets {
			if b.ID == "" || seen[b.ID] {
				return s, errors.New("antigravity usage: empty or duplicate bucket id")
			}
			if b.RemainingFraction == nil || math.IsNaN(*b.RemainingFraction) || math.IsInf(*b.RemainingFraction, 0) ||
				*b.RemainingFraction < 0 || *b.RemainingFraction > 1 {
				return s, errors.New("antigravity usage: invalid remaining_fraction")
			}
			seen[b.ID] = true
			used := (1.0 - *b.RemainingFraction) * 100.0
			if used == 0 {
				used = 0
			}
			var resetUnix int64
			if b.ResetTime != "" {
				t, err := time.Parse(time.RFC3339, b.ResetTime)
				if err != nil {
					return s, fmt.Errorf("antigravity usage: invalid reset_time: %w", err)
				}
				resetUnix = t.UTC().Unix()
				hasReset = true
			}
			parsed = append(parsed, agyBucket{id: b.ID, used: used, resetUnix: resetUnix, models: models, prefixes: prefixes})
		}
	}
	if len(parsed) == 0 {
		return s, errors.New("antigravity usage: no quota buckets")
	}
	for _, b := range parsed {
		if w, keep := agyWindow(b, hasReset, s.ExpiresAt); keep {
			s.Windows = append(s.Windows, w)
		}
	}
	return s, s.Validate()
}

// agyWindow turns one bucket into a quota window. Each pool is scoped to the
// catalog models its group covers, so an exhausted Claude pool never holds a
// Gemini model; a group that maps to no row keeps harness scope (fail-safe).
//
// An untouched 0%-used rolling window carries no reset timer yet. When other
// windows are active it is not evidence of a limit: a harness-scoped one is
// skipped (as before), and a model-scoped one is kept at 0% for the snapshot's
// own lifetime so its models read Available instead of uncovered/Unknown.
// A used bucket without reset_time stays fail-closed (Unknown).
func agyWindow(b agyBucket, hasReset bool, expires time.Time) (Window, bool) {
	used := b.used
	untouched := hasReset && b.resetUnix == 0 && b.used == 0
	if b.models == nil && len(b.prefixes) == 0 {
		if untouched {
			return Window{}, false
		}
		return window(b.id, "harness", nil, &used, b.resetUnix), true
	}
	w := window(b.id, "models", b.models, &used, b.resetUnix)
	w.ModelPrefixes = b.prefixes
	if untouched {
		w.ResetsAt = expires
	}
	return w, true
}

// agyGroupModels returns the catalog ids, aliases, effort-suffixed variants,
// and model prefixes of the harness rows a usage group covers: Gemini rows and
// "gemini-" prefix for "Gemini Models" / "Gemini", or every non-first-party
// row and "claude-"/"gpt-" prefixes for "Claude and GPT models" / "3p". It
// returns nil, nil when nothing matches, which keeps the pool harness-wide.
func agyGroupModels(group, harness string, entries []catalog.Entry) ([]string, []string) {
	name := strings.ToLower(strings.TrimSpace(group))
	if name == "" {
		return nil, nil
	}
	thirdParty := agyContainsAny(name, "3p", "third-party", "third party", "claude", "gpt")
	prefix := name
	if !thirdParty && strings.Contains(name, "gemini") {
		prefix = "gemini"
	}
	var ids []string
	for _, e := range entries {
		if e.Harness != harness || e.ID == "" {
			continue
		}
		hit := e.Provider != agyFirstPartyProvider
		if !thirdParty {
			hit = agyNamePrefix(e.ID, prefix) || agyNamePrefix(e.Family, prefix)
		}
		if hit {
			ids = appendAgyEntryIDs(ids, e)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	if thirdParty {
		return ids, []string{"claude-", "gpt-"}
	}
	if prefix == "gemini" {
		return ids, []string{"gemini-"}
	}
	return ids, nil
}

func appendAgyEntryIDs(ids []string, e catalog.Entry) []string {
	effs := agyEntryEfforts(e)
	add := func(s string) {
		if s != "" && !slices.Contains(ids, s) {
			ids = append(ids, s)
		}
	}
	add(e.ID)
	for _, eff := range effs {
		if eff != "" {
			add(e.ID + "-" + eff)
		}
	}
	for _, alias := range e.Aliases {
		if alias == "" {
			continue
		}
		add(alias)
		for _, eff := range effs {
			if eff != "" {
				add(alias + "-" + eff)
			}
		}
	}
	return ids
}

func agyEntryEfforts(e catalog.Entry) []string {
	if len(e.Efforts) > 0 {
		return e.Efforts
	}
	if len(e.EffortMap) == 0 {
		return nil
	}
	effs := make([]string, 0, len(e.EffortMap))
	for k := range e.EffortMap {
		if k != "" {
			effs = append(effs, k)
		}
	}
	slices.Sort(effs)
	return effs
}

func agyContainsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// agyNamePrefix reports whether s is name or starts with name followed by "-".
func agyNamePrefix(s, name string) bool {
	s = strings.ToLower(s)
	return s == name || strings.HasPrefix(s, name+"-")
}
