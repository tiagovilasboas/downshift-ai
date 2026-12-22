// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// AntigravityCLI uses Antigravity's read-only `agy --output-format json models`
// command. It relies on the CLI's existing session and never reads credentials
// or starts a login.
// Downshift by Tiago Vilas Boas
// https://github.com/tiagovilasboas/downshift-ai
type AntigravityCLI struct{ Bin string }

func (AntigravityCLI) Harness() string { return "antigravity" }
func (AntigravityCLI) Name() string    { return "agy-cli" }

var (
	agyLookPath       = exec.LookPath
	agyUserHomeDir    = os.UserHomeDir
	agyRunCLI         = runCLI
	agyCatalogEntries = func() []catalog.Entry { return catalog.Load().Entries() }
	agyANSI           = lazyre.New(`\x1b\[[0-?]*[ -/]*[@-~]`)
)

func (c AntigravityCLI) Discover(ctx context.Context) ([]Model, error) {
	bin := c.Bin
	if bin == "" {
		var err error
		bin, err = resolveAntigravityBin()
		if err != nil {
			return nil, err
		}
	}
	out, err := agyRunCLI(ctx, bin, "--output-format", "json", "models")
	if err != nil {
		return nil, fmt.Errorf("Antigravity models failed: %w", err)
	}
	models, err := parseAntigravityModels(out)
	if err != nil {
		return nil, err
	}
	return appendCatalogWireModels(c.Harness(), models, agyCatalogEntries()), nil
}

// appendCatalogWireModels adds subagent wire aliases declared in the catalog
// (entries whose canonical id equals their native_name, such as small-tier wire
// aliases that the parent model picker omits) only when the CLI reported at
// least one model for that provider and no CLI-reported model already maps to
// native_name == e.ID or an alias of e.
func appendCatalogWireModels(harness string, models []Model, entries []catalog.Entry) []Model {
	seen := make(map[string]bool, len(models))
	reportedStems := make(map[string]bool)
	for _, m := range models {
		seen[m.ID] = true
		if stem, _, ok := strings.Cut(strings.ToLower(m.ID), "-"); ok && stem != "" {
			reportedStems[stem] = true
		}
	}
	reportedProviders := make(map[string]bool)
	coveredNative := make(map[string]bool)
	for _, e := range entries {
		if e.Harness != harness {
			continue
		}
		matched := false
		for _, m := range models {
			if reportedModelMatchesEntry(m.ID, e) {
				matched = true
				break
			}
		}
		if matched {
			reportedProviders[e.Provider] = true
			if e.NativeName != "" {
				coveredNative[e.NativeName] = true
			}
			continue
		}
		if stem, _, ok := strings.Cut(strings.ToLower(e.Family), "-"); ok && reportedStems[stem] {
			reportedProviders[e.Provider] = true
		} else if stem, _, ok := strings.Cut(strings.ToLower(e.ID), "-"); ok && reportedStems[stem] {
			reportedProviders[e.Provider] = true
		}
	}
	for _, e := range entries {
		if e.Harness != harness || e.ID == "" || e.NativeName == "" || e.ID != e.NativeName {
			continue
		}
		if e.Routing == "explicit_only" || e.Routing == catalog.RoutingShadow || seen[e.ID] {
			continue
		}
		if !reportedProviders[e.Provider] || coveredNative[e.ID] {
			continue
		}
		alreadyReported := false
		for _, alias := range e.Aliases {
			if seen[alias] {
				alreadyReported = true
				break
			}
		}
		if alreadyReported {
			continue
		}
		seen[e.ID] = true
		models = append(models, Model{ID: e.ID})
	}
	return models
}

func reportedModelMatchesEntry(id string, e catalog.Entry) bool {
	if e.ID == id || e.NativeName == id {
		return true
	}
	for _, a := range e.Aliases {
		if a == id {
			return true
		}
	}
	return e.Family != "" && strings.HasPrefix(strings.ToLower(id), strings.ToLower(e.Family))
}

func resolveAntigravityBin() (string, error) {
	if p, err := agyLookPath("agy"); err == nil {
		if !trustedBinaryFn(p) {
			return "", errors.New("Antigravity CLI not installed (agy on a trusted path)")
		}
		return p, nil
	}
	home, err := agyUserHomeDir()
	if err != nil {
		return "", errors.New("Antigravity CLI not installed (agy)")
	}
	name := "agy"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	for _, dir := range []string{".gemini", ".local"} { // the app's copy, then the CLI installer's
		p := filepath.Join(home, dir, "bin", name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() && trustedBinaryFn(p) {
			return p, nil
		}
	}
	return "", errors.New("Antigravity CLI not installed (agy on a trusted path)")
}

func parseAntigravityModels(data []byte) ([]Model, error) {
	payload, err := AntigravityJSON(data)
	if err != nil {
		return nil, fmt.Errorf("antigravity models: %w", err)
	}
	var env struct {
		Status  string `json:"status"`
		Command struct {
			Name string `json:"name"`
			Data struct {
				Models []struct {
					ID    string `json:"id"`
					Label string `json:"label"`
				} `json:"models"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		return nil, fmt.Errorf("antigravity models: %w", err)
	}
	if env.Status != "SUCCESS" || env.Command.Name != "models" || len(env.Command.Data.Models) == 0 {
		return nil, errors.New("antigravity models: invalid or empty models payload")
	}

	seen := make(map[string]bool, len(env.Command.Data.Models))
	out := make([]Model, 0, len(env.Command.Data.Models))
	for _, m := range env.Command.Data.Models {
		if m.ID == "" || strings.TrimSpace(m.ID) != m.ID || seen[m.ID] {
			return nil, errors.New("antigravity models: empty or duplicate model id")
		}
		seen[m.ID] = true
	}
	// The picker lists one row per reasoning effort. A spawn may inherit any of
	// them from the parent, so the session carries the model family once, with
	// the effort suffix removed, and the catalog supplies the efforts. Only ids
	// the CLI reported are returned: discovery never adds one of its own.
	families := make(map[string]bool, len(env.Command.Data.Models))
	for _, m := range env.Command.Data.Models {
		id := stripAgyEffort(m.ID)
		if families[id] {
			continue
		}
		families[id] = true
		out = append(out, Model{ID: id, Display: m.Label})
	}
	return out, nil
}

// stripAgyEffort removes the trailing reasoning-effort word of a picker id.
func stripAgyEffort(id string) string {
	for _, effort := range []string{"-xhigh", "-high", "-medium", "-low"} {
		if base, ok := strings.CutSuffix(id, effort); ok && base != "" {
			return base
		}
	}
	return id
}

func extractJSONObject(data []byte) ([]byte, error) {
	offset := 0
	for offset < len(data) {
		nl := bytes.IndexByte(data[offset:], '\n')
		var line []byte
		if nl == -1 {
			line = data[offset:]
		} else {
			line = data[offset : offset+nl]
		}
		trimmed := bytes.TrimSpace(line)
		if bytes.HasPrefix(trimmed, []byte("{")) {
			idx := bytes.IndexByte(line, '{')
			return data[offset+idx:], nil
		}
		if nl == -1 {
			break
		}
		offset += nl + 1
	}
	return nil, errors.New("missing JSON object payload")
}
