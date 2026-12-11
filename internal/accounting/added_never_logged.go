// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// neverLoggedLabels are the costs a log can show evidence for without ever
// holding a row for them. Both come from Downshift's MCP server (the result
// text of its tools, the fixed context at its initialization), so a row of one
// of its tools (mcp_tool) proves the server ran in the scope. Kinds with no
// such signal (session start, advice, nudge, compactor note) can legitimately
// never fire on a machine and stay unflagged.
var neverLoggedLabels = []struct{ kind, label string }{
	{execwrap.EntryAddedMCP, "MCP results"},
	{execwrap.EntryAddedFixedContext, "fixed context"},
}

// AddedNeverLogged lists the added-context kinds with no row anywhere in the
// log while the scope's rows show the cost exists: its MCP server answered a
// tool call. Those costs are missing from the net (an older binary, or the
// logging never fired). Nil when there is no such evidence.
func AddedNeverLogged(evs []execwrap.Event, scope Scope, now time.Time) []string {
	logged := map[string]bool{}
	mcpUsed := false
	for _, ev := range evs {
		if ev.Passthrough == execwrap.PassthroughAdded {
			logged[ev.Entry] = true
		}
		if ev.Entry == execwrap.EntryMCPTool && inScopeRow(ev, scope, now) {
			mcpUsed = true
		}
	}
	if !mcpUsed {
		return nil
	}
	var out []string
	for _, k := range neverLoggedLabels {
		if !logged[k.kind] {
			out = append(out, k.kind)
		}
	}
	return out
}

// inScopeRow reports whether ev belongs to the scope's window or session.
func inScopeRow(ev execwrap.Event, scope Scope, now time.Time) bool {
	switch scope.Kind {
	case ScopeSession:
		return ev.Session == scope.SessionHash
	case ScopeDays:
		t, err := time.Parse(time.RFC3339, ev.TS)
		return err == nil && scope.Days > 0 && t.After(now.Add(-time.Duration(scope.Days)*24*time.Hour))
	}
	return true
}

// AddedNeverLoggedNote is the sentence for AddedNeverLogged, "" for none.
func AddedNeverLoggedNote(kinds []string) string {
	var names []string
	for _, kind := range kinds {
		for _, k := range neverLoggedLabels {
			if k.kind == kind {
				names = append(names, k.label)
			}
		}
	}
	if len(names) == 0 {
		return ""
	}
	return "No row yet for: " + strings.Join(names, ", ") + "; these costs are not subtracted (update Downshift, or they start at the next session)."
}

// AddedNotes are the coverage lines of the added-context costs, the one
// wording every surface prints: logged-from dates, then never-logged kinds.
func (q DataQuality) AddedNotes() []string {
	var out []string
	if n := AddedLoggedFromNote(q.AddedLoggedFrom); n != "" {
		out = append(out, n)
	}
	if n := AddedNeverLoggedNote(q.AddedNeverLogged); n != "" {
		out = append(out, n)
	}
	return out
}
