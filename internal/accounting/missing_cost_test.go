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
	fixed := func(h, scope string, n int64) execwrap.Event {
		return execwrap.Event{TS: ts, Passthrough: execwrap.PassthroughAdded, Entry: execwrap.EntryAddedFixedContext, Harness: h, Scope: scope, AddedBytes: n}
	}
	sizes := func(spawns map[string]int) FixedSizes {
		return FixedSizes{
			Steering:        func(h string) int { return map[string]int{"claude-code": 1000, "codex": 400}[h] },
			MCPInstructions: func(h string) int { return map[string]int{"claude-code": 900}[h] },
			ReloadsPerSpawn: func(h string) (bool, bool) { return h == "claude-code", h == "claude-code" },
			Spawns:          spawns,
		}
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
		{"not flagged: no bound", []execwrap.Event{hook("claude-code", "a", ts)}, false, sizes(map[string]int{"claude-code": 5}), 0, nil},
		{"steering never logged: sessions × steering, plus spawns × (steering + MCP)",
			[]execwrap.Event{hook("claude-code", "a", ts), hook("claude-code", "b", ts), hook("claude-code", "a", ts)}, true,
			sizes(map[string]int{"claude-code": 3}), 2*1000 + 3*(1000+900), []string{"steering", "MCP instructions"}},
		{"codex: sessions only, nothing reloaded per spawn",
			[]execwrap.Event{hook("codex", "a", ts)}, true, sizes(map[string]int{"codex": 4}), 400, []string{"steering"}},
		{"session steering logged, older writer: spawns owed minus spawn bytes logged",
			[]execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "", 1000), fixed("claude-code", execwrap.ScopeSpawn, 1000)}, true,
			sizes(map[string]int{"claude-code": 2}), 2*1900 - 1000, []string{"steering", "MCP instructions"}},
		{"all spawn bytes logged: nothing owed",
			[]execwrap.Event{hook("claude-code", "a", ts), fixed("claude-code", "", 1000), fixed("claude-code", execwrap.ScopeSpawn, 1900)}, true,
			sizes(map[string]int{"claude-code": 1}), 0, nil},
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

func TestMissingCostNote(t *testing.T) {
	if MissingCostNote(MissingCost{}) != "" {
		t.Error("no bound, no note")
	}
	note := MissingCostNote(MissingCost{UpperBytes: 3 << 20, Parts: []string{"steering", "MCP instructions"}})
	for _, s := range []string{"Estimated", "up to ~3.0 MiB lower", "steering, MCP instructions", "not subtracted from the measured net"} {
		if !strings.Contains(note, s) {
			t.Errorf("note %q lacks %q", note, s)
		}
	}
	q := DataQuality{MissingCostUpperBytes: 2048, MissingCostParts: []string{"steering"}}
	if notes := q.AddedNotes(); len(notes) != 1 || !strings.Contains(notes[0], "~2.0 KiB") {
		t.Errorf("AddedNotes = %v, want the bound sentence", notes)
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
