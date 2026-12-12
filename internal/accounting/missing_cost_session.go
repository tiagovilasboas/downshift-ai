// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Labels of the parts the missing-cost estimate covers, in print order.
const (
	partSteering = "steering"
	partListing  = "skill and agent listing"
	partMCP      = "MCP instructions"
)

// sessionKey is one (harness, hashed session).
type sessionKey struct{ harness, session string }

// sessionFixedRows is what one session logged of its own once-per-session
// fixed context: main rows (Part empty: the steering row of the hook and the
// MCP server's row, which carry the same labels) and whether it has its
// listing row. A row charged again after /clear or a compaction (Scope clear
// or compact) counts too: a session id that is new after /clear gets only
// those rows, and the marker they claim keeps it from getting any other.
type sessionFixedRows struct {
	main    int
	listing bool
}

// sessionFixedCoverage reads, over the whole log (a session's row may sit
// before the window), each session's own once-per-session fixed-context rows.
func sessionFixedCoverage(evs []execwrap.Event) map[sessionKey]sessionFixedRows {
	out := map[sessionKey]sessionFixedRows{}
	for _, ev := range evs {
		if ev.Passthrough != execwrap.PassthroughAdded || ev.Entry != execwrap.EntryAddedFixedContext || !sessionScope(ev.Scope) || ev.Session == "" {
			continue
		}
		k := sessionKey{ev.Harness, ev.Session}
		r := out[k]
		if ev.Part == execwrap.PartListing {
			r.listing = true
		} else {
			r.main++
		}
		out[k] = r
	}
	return out
}

// olderSessions marks the sessions whose last hook row predates the first
// session fixed-context row of their harness: an older Downshift logged them,
// so they can never get those rows. With no such row for the harness, none is
// marked (nothing says when logging began).
func olderSessions(evs []execwrap.Event) map[sessionKey]bool {
	first := map[string]time.Time{}
	last := map[sessionKey]time.Time{}
	for _, ev := range evs {
		t, err := time.Parse(time.RFC3339, ev.TS)
		if err != nil || ev.Harness == "" {
			continue
		}
		if ev.Passthrough == execwrap.PassthroughAdded && ev.Entry == execwrap.EntryAddedFixedContext && sessionScope(ev.Scope) {
			if f, ok := first[ev.Harness]; !ok || t.Before(f) {
				first[ev.Harness] = t
			}
		}
		if (ev.Entry == execwrap.EntryHook || ev.Entry == execwrap.EntryPostToolUse) && ev.Session != "" {
			if k := (sessionKey{ev.Harness, ev.Session}); t.After(last[k]) {
				last[k] = t
			}
		}
	}
	out := map[sessionKey]bool{}
	for k, t := range last {
		if f, ok := first[k.harness]; ok && t.Before(f) {
			out[k] = true
		}
	}
	return out
}

// sessionScope reports whether a fixed-context row of Scope charges the
// session's own context (once per session, or again for a rebuild), not a
// subagent's.
func sessionScope(scope string) bool {
	return scope == "" || scope == execwrap.ScopeClear || scope == execwrap.ScopeCompact
}

// sizedPart is one part of the fixed context and its estimated bytes.
type sizedPart struct {
	label string
	bytes int64
}

// sessionOwed is what one session owes of its once-per-session fixed context
// given its own rows: the main parts it has fewer rows for (largest first,
// since a lone main row cannot say whether it is the steering or the MCP
// server's), plus the listing when it has no listing row.
func sessionOwed(rows sessionFixedRows, steer, mcp, listing int64) []sizedPart {
	var main []sizedPart
	if steer > 0 {
		main = append(main, sizedPart{partSteering, steer})
	}
	if mcp > 0 {
		main = append(main, sizedPart{partMCP, mcp})
	}
	sort.SliceStable(main, func(i, j int) bool { return main[i].bytes > main[j].bytes })
	var out []sizedPart
	for i := 0; i < len(main)-rows.main; i++ {
		out = append(out, main[i])
	}
	if listing > 0 && !rows.listing {
		out = append(out, sizedPart{partListing, listing})
	}
	return out
}
