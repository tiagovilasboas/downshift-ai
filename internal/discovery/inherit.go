// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// A harness ships new models before the embedded catalog lists them. A model
// the catalog has no row for inherits the tier of a model it succeeds, so the
// newest model of a line is routed instead of an older one:
//
//   - successor: the harness itself says this model replaces another
//     (Model.Replaces, for example Codex's "upgrade" field);
//   - line: the id equals a catalog id of the same harness except for its
//     version numbers, and its version is newer ("gpt-6.2-sol" after
//     "gpt-6.1-sol"). An older version never inherits.
//
// The tier still comes from a catalog row; the name only says which row. A
// row that is explicit-only, shadow or has no tier passes nothing on: such a
// model stays unranked, never a target.

// Inheritance records a discovered id that took its tier from a catalog row.
type Inheritance struct {
	ID   string `json:"id"`
	From string `json:"from"`
	// Via is "successor" (the harness declared it) or "line" (same id but a
	// newer version).
	Via string `json:"via"`
}

const (
	viaSuccessor = "successor"
	viaLine      = "line"
)

// entryLister is the optional catalog capability line inheritance needs.
// *catalog.Catalog provides it; a catalog without it inherits by successor only.
type entryLister interface {
	Entries() []catalog.Entry
}

// versionRun is a version inside an id: "6", "6.1", "4-5", "4-5-20251001".
var versionRun = lazyre.New(`\d+(?:[.-]\d+)*`)

// lineOf is an id with its versions replaced by "#": "gpt-6.1-sol" and
// "gpt-6.2-sol" are both "gpt-#-sol". An id without a version has no line.
func lineOf(id string) string {
	lower := strings.ToLower(id)
	if !versionRun.MatchString(lower) {
		return ""
	}
	return versionRun.ReplaceAllString(lower, "#")
}

// passesTier reports whether a catalog row may give its tier to another id.
func passesTier(e catalog.Entry) bool {
	if e.Routing == "explicit_only" || e.Routing == catalog.RoutingShadow {
		return false
	}
	_, ranked := tierRank[strings.ToLower(e.Tier)]
	return ranked
}

// inheritEntry finds the catalog row an unranked model takes its tier from.
// The returned entry carries the model's own id.
func inheritEntry(harness string, m Model, cat Catalog) (catalog.Entry, Inheritance, bool) {
	if cat == nil || m.Gateway || m.Tier != "" {
		return catalog.Entry{}, Inheritance{}, false
	}
	provider, rest, qualified := strings.Cut(m.ID, "/")
	if qualified && (provider == catalog.AllowlistProvider || provider == "9router") {
		return catalog.Entry{}, Inheritance{}, false
	}
	for _, prev := range m.Replaces {
		if e, ok := cat.EntryFor(harness, prev); ok && passesTier(e) {
			return adopt(e, m.ID), Inheritance{ID: m.ID, From: e.ID, Via: viaSuccessor}, true
		}
	}
	lister, ok := cat.(entryLister)
	bare := m.ID // the catalog names a model without its "provider/"
	if qualified {
		bare = rest
	}
	line := lineOf(bare)
	if !ok || line == "" {
		return catalog.Entry{}, Inheritance{}, false
	}
	var best catalog.Entry
	found := false
	for _, e := range lister.Entries() {
		if e.Harness != harness || lineOf(e.ID) != line {
			continue
		}
		if !found || compareNumbers(e.ID, best.ID) > 0 {
			best, found = e, true
		}
	}
	// The newest row of the line decides: the model must be newer than it,
	// and if that row may not pass a tier, none does.
	if !found || compareNumbers(bare, best.ID) <= 0 || !passesTier(best) {
		return catalog.Entry{}, Inheritance{}, false
	}
	return adopt(best, m.ID), Inheritance{ID: m.ID, From: best.ID, Via: viaLine}, true
}

func adopt(e catalog.Entry, id string) catalog.Entry {
	e.ID = id
	e.Aliases = nil
	e.NativeName = ""
	return e
}

// groupKey puts every version of a catalog family in one group ("gpt-6-sol",
// "gpt-6.1-sol" and an inherited "gpt-6.2-sol" are all "gpt-#-sol"), so only
// the newest of a line with the same tier, effort and provider is routed (a
// newer version on one provider does not replace another provider's). A family
// without a version, or a gateway id, keeps its own key.
func groupKey(m Model, e catalog.Entry) string {
	provider, _, qualified := strings.Cut(m.ID, "/")
	effort := strings.ToLower(e.Effort)
	if qualified && !m.Gateway {
		effort += "|" + provider
	}
	if e.Family == "" {
		if qualified {
			return "id:" + m.ID
		}
		return "id:" + e.ID
	}
	if !m.Gateway {
		if line := lineOf(e.Family); line != "" {
			return "line:" + line + "|" + strings.ToLower(e.Tier) + "|" + effort
		}
	}
	return strings.ToLower(e.Family) + "|" + effort
}
