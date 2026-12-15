// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"reflect"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// The all-time window (Days <= 0) gets the same coverage note as 7d and 30d:
// the dates come from the first recorded row of each added kind, measured from
// the log's first run.
func TestAllTimeWindowCoverage(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	run := func(ago time.Duration) execwrap.Event {
		return execwrap.Event{TS: now.Add(-ago).Format(time.RFC3339), Family: "other", RawBytes: 10}
	}
	nudge := execwrap.AddedEvent(execwrap.EntryAddedNudge, "h", "s", 10, now.Add(-6*day))
	cases := []struct {
		name  string
		evs   []execwrap.Event
		scope Scope
		want  map[string]string
	}{
		{"all time names the first logged date", []execwrap.Event{run(200 * day), nudge}, Scope{Kind: ScopeDays, Days: 0}, map[string]string{execwrap.EntryAddedNudge: "2026-12-08"}},
		{"negative days is all time", []execwrap.Event{run(200 * day), nudge}, Scope{Kind: ScopeDays, Days: -1}, map[string]string{execwrap.EntryAddedNudge: "2026-12-08"}},
		{"7 days unchanged: first run is inside, nothing to say", []execwrap.Event{run(200 * day), nudge}, Scope{Kind: ScopeDays, Days: 7}, nil},
		{"log starts with the logging", []execwrap.Event{nudge, run(6*day - time.Hour)}, Scope{Kind: ScopeDays, Days: 0}, nil},
		{"session scope stays empty", []execwrap.Event{run(200 * day), nudge}, Scope{Kind: ScopeSession, SessionHash: "s"}, nil},
	}
	for _, c := range cases {
		if got := AddedLoggedFrom(c.evs, c.scope, now); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// With Days <= 0 every row is in scope, so the never-logged detection and the
// missing-cost estimate no longer see an empty window.
func TestAllTimeScopeSeesEveryRow(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	old := execwrap.Event{TS: now.Add(-400 * 24 * time.Hour).Format(time.RFC3339), Entry: execwrap.EntryMCPTool, Family: execwrap.FamilyMCPServer, Harness: "unknown"}
	want := []string{execwrap.EntryAddedMCP, execwrap.EntryAddedFixedContext}
	if got := AddedNeverLogged([]execwrap.Event{old}, Scope{Kind: ScopeDays}, now, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("all time never-logged = %v, want %v", got, want)
	}
	if got := AddedNeverLogged([]execwrap.Event{old}, Scope{Kind: ScopeDays, Days: 7}, now, nil); got != nil {
		t.Errorf("7d must stay empty for a 400d-old row, got %v", got)
	}
	hook := execwrap.Event{TS: old.TS, Entry: execwrap.EntryHook, Session: "s", Harness: "claude-code", Family: "other", RawBytes: 10}
	sz := FixedSizes{Steering: func(string) int { return 1000 }}
	if m := MissingCostUpper([]execwrap.Event{hook}, Scope{Kind: ScopeDays}, now, true, sz); m.UpperBytes != 1000 {
		t.Errorf("all-time missing cost = %+v, want 1000 upper bytes", m)
	}
	if m := MissingCostUpper([]execwrap.Event{hook}, Scope{Kind: ScopeDays, Days: 7}, now, true, sz); m.UpperBytes != 0 {
		t.Errorf("7d must not count a 400d-old session, got %+v", m)
	}
}
