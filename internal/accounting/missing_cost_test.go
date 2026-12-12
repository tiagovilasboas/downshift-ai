// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

func TestMissingCostUpper(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	old := now.Add(-30 * 24 * time.Hour).Format(time.RFC3339)
	hook := func(h, s, at string) execwrap.Event {
		return execwrap.Event{TS: at, Entry: execwrap.EntryHook, Harness: h, Session: s, Family: "other"}
	}
	fixed := func(h, s, scope string, n int64) execwrap.Event {
		return execwrap.Event{TS: ts, Passthrough: execwrap.PassthroughAdded, Entry: execwrap.EntryAddedFixedContext, Harness: h, Session: s, Scope: scope, AddedBytes: n}
	}
	listingRow := func(h, s string) execwrap.Event {
		ev := fixed(h, s, "", 300)
		ev.Part = execwrap.PartListing
		return ev
	}
	clearListing := func(h, s string) execwrap.Event {
		ev := fixed(h, s, execwrap.ScopeClear, 300)
		ev.Part = execwrap.PartListing
		return ev
	}
	sizes := func(spawns map[string]int) FixedSizes {
		return FixedSizes{
			Steering:        func(h string) int { return map[string]int{"claude-code": 1000, "codex": 400}[h] },
			MCPInstructions: func(h string) int { return map[string]int{"claude-code": 900}[h] },
			ReloadsPerSpawn: func(h string) (bool, bool) { return h == "claude-code", h == "claude-code" },
			Spawns:          spawns,
		}
	}
	full := func(spawns map[string]int) FixedSizes {
		sz := sizes(spawns)
		sz.Listing = func(h string) int { return map[string]int{"claude-code": 300}[h] }
		sz.MCPSession = func(h string) int { return map[string]int{"claude-code": 900}[h] }
		return sz
	}
	days := Scope{Kind: ScopeDays, Days: 7}
	cases := []struct {
		name      string
		evs       []execwrap.Event
		flagged   bool
		sz        FixedSizes
		want      int64
		wantParts []string
	}{
		{"not flagged: no estimate", []execwrap.Event{hook("claude-code", "a", ts)}, false, sizes(map[string]int{"claude-code": 5}), 0, nil},
		{"steering never logged: sessions × steering, plus spawns × (steering + MCP)",
			[]execwrap.Event{hook("claude-code", "a", ts), hook("claude-code", "b", ts), hook("claude-code", "a", ts)}, true,
			sizes(map[string]int{"claude-code": 3}), 2*1000 + 3*(1000+900), []string{"steering", "MCP instructions"}},
		{"codex: sessions only, nothing reloaded per spawn",
			[]execwrap.Event{hook("codex", "a", ts)}, true, sizes(map[string]int{"codex": 4}), 400, []string{"steering"}},
		{"session steering logged, older writer: spawns owed minus spawn bytes logged",
			[]execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "a", "", 1000), fixed("claude-code", "a", execwrap.ScopeSpawn, 1000)}, true,
			sizes(map[string]int{"claude-code": 2}), 2*1900 - 1000, []string{"steering", "MCP instructions"}},
		{"all spawn bytes logged: nothing owed",
			[]execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "a", "", 1000), fixed("claude-code", "a", execwrap.ScopeSpawn, 1900)}, true,
			sizes(map[string]int{"claude-code": 1}), 0, nil},
		{"another session's row covers no other session",
			[]execwrap.Event{hook("claude-code", "a", ts), hook("claude-code", "b", ts), fixed("claude-code", "b", "", 1000)}, true,
			sizes(nil), 1000, []string{"steering"}},
		{"a row without session covers no session",
			[]execwrap.Event{hook("codex", "a", ts), fixed("codex", "", "", 400)}, true, sizes(nil), 400, []string{"steering"}},
		{"a session's own row from before the window covers it",
			[]execwrap.Event{hook("codex", "a", ts), {TS: old, Passthrough: execwrap.PassthroughAdded, Entry: execwrap.EntryAddedFixedContext, Harness: "codex", Session: "a", AddedBytes: 400}}, true,
			sizes(nil), 0, nil},
		{"spawn rows do not cover the session",
			[]execwrap.Event{hook("codex", "a", ts), fixed("codex", "a", execwrap.ScopeSpawn, 400)}, true, sizes(nil), 400, []string{"steering"}},
		{"uncovered session: steering + listing + MCP fixed",
			[]execwrap.Event{hook("claude-code", "a", ts)}, true, full(nil), 1000 + 300 + 900, []string{"steering", "skill and agent listing", "MCP instructions"}},
		{"one main row: the larger part is charged, listing logged",
			[]execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "a", "", 900), listingRow("claude-code", "a")}, true,
			full(nil), 1000, []string{"steering"}},
		{"both main rows, no listing row: listing only",
			[]execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "a", "", 1000), fixed("claude-code", "a", "", 900)}, true,
			full(nil), 300, []string{"skill and agent listing"}},
		{"fully covered session", []execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "a", "", 1000),
			fixed("claude-code", "a", "", 900), listingRow("claude-code", "a")}, true, full(nil), 0, nil},
		{"listing row of another session", []execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "a", "", 1000),
			fixed("claude-code", "a", "", 900), listingRow("claude-code", "b")}, true, full(nil), 300, []string{"skill and agent listing"}},
		{"new id after /clear: its clear rows cover it", []execwrap.Event{hook("claude-code", "b", ts), fixed("claude-code", "b", execwrap.ScopeClear, 1000),
			fixed("claude-code", "b", execwrap.ScopeClear, 900), clearListing("claude-code", "b")}, true, full(nil), 0, nil},
		{"rebuild rows on a covered session owe nothing more", []execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "a", "", 1000),
			fixed("claude-code", "a", "", 900), listingRow("claude-code", "a"), fixed("claude-code", "a", execwrap.ScopeCompact, 1000),
			fixed("claude-code", "a", execwrap.ScopeClear, 1000)}, true, full(nil), 0, nil},
		{"rebuild rows do not lower the spawn estimate", []execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "a", "", 1000),
			fixed("claude-code", "a", execwrap.ScopeClear, 1900)}, true, sizes(map[string]int{"claude-code": 1}), 1900, []string{"steering", "MCP instructions"}},
		{"sessions outside the window are not counted",
			[]execwrap.Event{hook("codex", "a", old)}, true, sizes(nil), 0, nil},
		{"unknown sizes: nothing estimated", []execwrap.Event{hook("claude-code", "a", ts)}, true,
			FixedSizes{Spawns: map[string]int{"claude-code": 9}}, 0, nil},
	}
	for _, c := range cases {
		got := MissingCostUpper(c.evs, days, now, c.flagged, c.sz)
		if got.UpperBytes != c.want || !reflect.DeepEqual(got.Parts, c.wantParts) {
			t.Errorf("%s: got %d %v, want %d %v", c.name, got.UpperBytes, got.Parts, c.want, c.wantParts)
		}
	}
}

func TestMCPCallsInScope(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	recent := now.Add(-time.Hour).Format(time.RFC3339Nano)
	evs := []telemetry.Event{
		{Timestamp: recent, Outcome: telemetry.OutcomeMCPTool},
		{Timestamp: recent, Outcome: telemetry.OutcomeMCPTool},
		{Timestamp: now.Add(-30 * 24 * time.Hour).Format(time.RFC3339Nano), Outcome: telemetry.OutcomeMCPTool},
		{Timestamp: recent, Harness: "claude-code", Entry: telemetry.EntryHook},
	}
	cases := []struct {
		name  string
		scope Scope
		want  int
	}{
		{"window", Scope{Kind: ScopeDays, Days: 7}, 2},
		{"whole log", Scope{Kind: ScopeAll}, 3},
		{"session scope: the records carry no session", Scope{Kind: ScopeSession, SessionHash: "a"}, 0},
	}
	for _, c := range cases {
		if got := MCPCallsInScope(evs, c.scope, now); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestMissingCostNote(t *testing.T) {
	if MissingCostNote(MissingCost{}) != "" {
		t.Error("no estimate, no note")
	}
	note := MissingCostNote(MissingCost{UpperBytes: 3 << 20, Parts: []string{"steering", "MCP instructions"}})
	for _, s := range []string{"Estimated", "may be ~3.0 MiB lower", "steering, MCP instructions", "an estimate, not subtracted from the measured net"} {
		if !strings.Contains(note, s) {
			t.Errorf("note %q lacks %q", note, s)
		}
	}
	q := DataQuality{MissingCostUpperBytes: 2048, MissingCostParts: []string{"steering"}}
	if notes := q.AddedNotes(); len(notes) != 1 || !strings.Contains(notes[0], "~2.0 KiB") {
		t.Errorf("AddedNotes = %v, want the estimate sentence", notes)
	}
	for _, s := range []string{"up to", "upper bound"} {
		if strings.Contains(note, s) {
			t.Errorf("note %q still says %q", note, s)
		}
	}
}

func TestSpawnsByHarness(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339Nano)
	evs := []telemetry.Event{
		{Timestamp: ts, Harness: "claude-code", SessionID: "a", Entry: telemetry.EntryHook},
		{Timestamp: ts, Harness: "claude-code", SessionID: "b", Entry: telemetry.EntryHook},
		{Timestamp: ts, Harness: "claude-code", SessionID: "a", Entry: telemetry.EntryHook, Outcome: telemetry.OutcomeBlocked},
		{Timestamp: ts, Harness: "claude-code", SessionID: "a"},
		{Timestamp: now.Add(-30 * 24 * time.Hour).Format(time.RFC3339Nano), Harness: "codex", Entry: telemetry.EntryHook},
	}
	cases := []struct {
		name  string
		scope Scope
		want  map[string]int
	}{
		{"window: blocked, non-decision and old rows dropped", Scope{Kind: ScopeDays, Days: 7}, map[string]int{"claude-code": 2}},
		{"one session", Scope{Kind: ScopeSession, SessionHash: "a"}, map[string]int{"claude-code": 1}},
	}
	for _, c := range cases {
		if got := SpawnsByHarness(evs, c.scope, now); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// The MCP results part: owed when the MCP server answered in scope and the
// log has no added_mcp row; sized only by measured mcp_tool bytes, the calls
// without a byte count named as unsized, never guessed.
func TestMissingCostMCPResults(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	old := now.Add(-30 * 24 * time.Hour).Format(time.RFC3339)
	days := Scope{Kind: ScopeDays, Days: 7}
	tool := func(at string, emitted int64) execwrap.Event {
		return execwrap.Event{TS: at, Entry: execwrap.EntryMCPTool, Harness: "unknown", EmittedBytes: emitted}
	}
	added := execwrap.Event{TS: ts, Passthrough: execwrap.PassthroughAdded, Entry: execwrap.EntryAddedMCP, Harness: "claude-code", AddedBytes: 100}
	cases := []struct {
		name      string
		evs       []execwrap.Event
		calls     int
		flagged   bool
		wantBytes int64
		wantParts []string
		wantUnsiz []string
	}{
		{"calls only: named, unsized, no bytes invented", nil, 4, true, 0, []string{"MCP results"}, []string{"MCP results of 4 plan or delegate calls"}},
		{"one call", nil, 1, true, 0, []string{"MCP results"}, []string{"MCP results of 1 plan or delegate call"}},
		{"mcp_tool rows are sized by their emitted bytes", []execwrap.Event{tool(ts, 700), tool(ts, 300), tool(old, 9000)}, 0, true, 1000, []string{"MCP results"}, nil},
		{"rows and calls: sized part plus unsized calls", []execwrap.Event{tool(ts, 700)}, 2, true, 700, []string{"MCP results"}, []string{"MCP results of 2 plan or delegate calls"}},
		{"an added_mcp row anywhere: nothing owed", []execwrap.Event{added}, 3, true, 0, nil, nil},
		{"no evidence", nil, 0, true, 0, nil, nil},
		{"not flagged", nil, 3, false, 0, nil, nil},
	}
	for _, c := range cases {
		got := MissingCostUpper(c.evs, days, now, c.flagged, FixedSizes{MCPCalls: c.calls})
		if got.UpperBytes != c.wantBytes || !reflect.DeepEqual(got.Parts, c.wantParts) || !reflect.DeepEqual(got.Unsized, c.wantUnsiz) {
			t.Errorf("%s: got %d %v %v, want %d %v %v", c.name, got.UpperBytes, got.Parts, got.Unsized, c.wantBytes, c.wantParts, c.wantUnsiz)
		}
	}
}

func TestMissingCostNoteUnsized(t *testing.T) {
	only := MissingCostNote(MissingCost{Parts: []string{"MCP results"}, Unsized: []string{"MCP results of 4 plan or delegate calls"}})
	for _, s := range []string{"Not sized", "4 plan or delegate calls", "not subtracted"} {
		if !strings.Contains(only, s) {
			t.Errorf("unsized-only note %q lacks %q", only, s)
		}
	}
	both := MissingCostNote(MissingCost{UpperBytes: 2048, Parts: []string{"steering", "MCP results"}, Unsized: []string{"MCP results of 2 plan or delegate calls"}})
	for _, s := range []string{"~2.0 KiB", "steering, MCP results", "Not in that figure", "2 plan or delegate calls"} {
		if !strings.Contains(both, s) {
			t.Errorf("note %q lacks %q", both, s)
		}
	}
}
