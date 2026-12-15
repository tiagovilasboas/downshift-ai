// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// neverLoggedLabels are the costs a log can show evidence for without ever
// holding a row for them. Kinds with no such signal (session start, advice,
// nudge, compactor note) can legitimately never fire on a machine and stay
// unflagged.
var neverLoggedLabels = []struct{ kind, label string }{
	{execwrap.EntryAddedMCP, "MCP results"},
	{execwrap.EntryAddedFixedContext, "fixed context"},
}

// AddedNeverLogged lists the added-context kinds with no row in the log while
// the scope's rows show the cost exists. Those costs are missing from the net
// (an older binary, or the logging never fired). Nil when there is no evidence.
// It is AddedNeverLoggedWith with no plan or delegate calls known.
func AddedNeverLogged(evs []execwrap.Event, scope Scope, now time.Time, steeringInstalled func(harness string) bool) []string {
	return AddedNeverLoggedWith(evs, scope, now, steeringInstalled, 0)
}

// AddedNeverLoggedWith is AddedNeverLogged with mcpCalls, the plan and
// delegate calls Downshift's MCP server recorded in scope (MCPCallsInScope).
//
// Evidence of MCP use: an mcp_tool row in scope (a tool cut its result) or
// mcpCalls > 0 (a plan or delegate result went back to the model). Either
// proves Downshift's MCP server answered, so the MCP results and its fixed
// context are owed while the log holds no row of that kind at all. Both
// signals carry no session (the server cannot tell it across harnesses), so a
// session scope never sees them: no row of the exec log ties MCP use to a
// session except the added rows themselves, and the per-session stamps are
// written by the same call that writes the fixed-context row. Separately, a
// hooked session in scope on a harness whose steering is installed
// (steeringInstalled, decided by the caller; nil means unknown) owes the fixed
// context when the log holds no added_fixed_context row for that harness at
// all.
func AddedNeverLoggedWith(evs []execwrap.Event, scope Scope, now time.Time, steeringInstalled func(harness string) bool, mcpCalls int) []string {
	logged := map[string]bool{}
	fixedFor := map[string]bool{}
	mcpUsed := mcpCalls > 0
	hooked := map[string]bool{}
	for _, ev := range evs {
		if ev.Passthrough == execwrap.PassthroughAdded {
			logged[ev.Entry] = true
			if ev.Entry == execwrap.EntryAddedFixedContext {
				fixedFor[ev.Harness] = true
			}
		}
		if !inScopeRow(ev, scope, now) {
			continue
		}
		if ev.Entry == execwrap.EntryMCPTool {
			mcpUsed = true
		}
		if (ev.Entry == execwrap.EntryHook || ev.Entry == execwrap.EntryPostToolUse) && ev.Session != "" && ev.Harness != "" {
			hooked[ev.Harness] = true
		}
	}
	steering := len(owedFixedHarnesses(hooked, fixedFor, steeringInstalled)) > 0
	var out []string
	for _, k := range neverLoggedLabels {
		if (k.kind == execwrap.EntryAddedFixedContext && steering) || (mcpUsed && !logged[k.kind]) {
			out = append(out, k.kind)
		}
	}
	return out
}

// FixedContextOwedBy names the harnesses whose hooked sessions in scope owe
// the fixed context with no added_fixed_context row for that harness at all
// (the steering half of AddedNeverLoggedWith), sorted. The note names them so a
// reader with rows on one harness is not told the whole kind is missing.
func FixedContextOwedBy(evs []execwrap.Event, scope Scope, now time.Time, steeringInstalled func(harness string) bool) []string {
	fixedFor := map[string]bool{}
	hooked := map[string]bool{}
	for _, ev := range evs {
		if ev.Passthrough == execwrap.PassthroughAdded && ev.Entry == execwrap.EntryAddedFixedContext {
			fixedFor[ev.Harness] = true
		}
		if !inScopeRow(ev, scope, now) {
			continue
		}
		if (ev.Entry == execwrap.EntryHook || ev.Entry == execwrap.EntryPostToolUse) && ev.Session != "" && ev.Harness != "" {
			hooked[ev.Harness] = true
		}
	}
	return owedFixedHarnesses(hooked, fixedFor, steeringInstalled)
}

func owedFixedHarnesses(hooked, fixedFor map[string]bool, steeringInstalled func(harness string) bool) []string {
	var out []string
	for h := range hooked {
		if !fixedFor[h] && steeringInstalled != nil && steeringInstalled(h) {
			out = append(out, h)
		}
	}
	sort.Strings(out)
	return out
}

// inScopeRow reports whether ev belongs to the scope's window or session.
func inScopeRow(ev execwrap.Event, scope Scope, now time.Time) bool {
	switch scope.Kind {
	case ScopeSession:
		return ev.Session == scope.SessionHash
	case ScopeDays:
		t, err := time.Parse(time.RFC3339, ev.TS)
		if scope.Days <= 0 {
			return true // all time: every row is in scope
		}
		return err == nil && t.After(now.Add(-time.Duration(scope.Days)*24*time.Hour))
	}
	return true
}

// AddedNeverLoggedNote is the sentence for AddedNeverLogged, "" for none.
func AddedNeverLoggedNote(kinds []string) string {
	return addedNeverLoggedNoteFor(kinds, nil)
}

// addedNeverLoggedNoteFor is AddedNeverLoggedNote naming, after "fixed
// context", the harnesses that owe it (FixedContextOwedBy) when known.
func addedNeverLoggedNoteFor(kinds, fixedOwedBy []string) string {
	var names []string
	for _, kind := range kinds {
		for _, k := range neverLoggedLabels {
			if k.kind == kind {
				label := k.label
				if kind == execwrap.EntryAddedFixedContext && len(fixedOwedBy) > 0 {
					label += " (" + strings.Join(fixedOwedBy, ", ") + ")"
				}
				names = append(names, label)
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
	if n := addedNeverLoggedNoteFor(q.AddedNeverLogged, q.FixedContextOwedBy); n != "" {
		out = append(out, n)
	}
	if q.HookWriterNote != "" {
		out = append(out, q.HookWriterNote)
	}
	if n := MissingCostNote(MissingCost{UpperBytes: q.MissingCostUpperBytes, Parts: q.MissingCostParts, OlderBytes: q.MissingCostOlderBytes, Unsized: q.MissingCostUnsized}); n != "" {
		out = append(out, n)
	}
	return out
}
