// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func repeatRuns(n int, base execwrap.Event) []execwrap.Event {
	out := make([]execwrap.Event, n)
	for i := range out {
		out[i] = base
	}
	return out
}

func repeatRow(harness, session, kept, exit string) execwrap.Event {
	return execwrap.Event{TS: time.Now().UTC().Format(time.RFC3339), Harness: harness, Session: session, Kept: kept,
		ExitClass: exit, Entry: execwrap.EntryPostToolUse, RawBytes: 9000, EmittedBytes: 1000, Compacted: true}
}

// Every harness gets the same step from the same rows: nothing in the
// diagnosis may depend on which harness wrote the log.
func TestRepeatFactsServeEveryHarness(t *testing.T) {
	for _, h := range core.AllHarnessCaps() {
		t.Run(h.Harness, func(t *testing.T) {
			facts := repeatFacts(repeatRuns(6, repeatRow(h.Harness, "s1", "aa", execwrap.ExitClassZero)), time.Time{})
			want := accounting.RepeatFact{Harness: h.Harness, Outputs: 1, Repeats: 5, Bytes: 5000}
			if len(facts) != 1 || facts[0] != want {
				t.Fatalf("facts = %+v, want %+v", facts, want)
			}
			plan := accounting.RankNextSteps(accounting.NextStepsInput{Repeats: facts})
			if len(plan.Steps) != 1 || plan.Steps[0].ID != accounting.StepRepeatedOutput {
				t.Fatalf("steps = %+v", plan.Steps)
			}
		})
	}
}

func TestRepeatFactsFilter(t *testing.T) {
	zero, fail := execwrap.ExitClassZero, execwrap.ExitClassNonZero
	with := func(e execwrap.Event, set func(*execwrap.Event)) execwrap.Event { set(&e); return e }
	at := func(e execwrap.Event, ago time.Duration) execwrap.Event {
		e.TS = time.Now().UTC().Add(-ago).Format(time.RFC3339)
		return e
	}
	base := repeatRow("codex", "s1", "aa", zero)
	tests := []struct {
		name     string
		events   []execwrap.Event
		repeats  int
		failures int
	}{
		{"two equal passing outputs are ordinary", repeatRuns(2, base), 0, 0},
		{"three count", repeatRuns(3, base), 2, 0},
		{"two equal failures count", repeatRuns(2, repeatRow("codex", "s1", "aa", fail)), 1, 1},
		{"a pass and a failure are not one group", append(repeatRuns(2, base), repeatRow("codex", "s1", "aa", fail)), 0, 0},
		{"other sessions do not add up", append(repeatRuns(2, base), repeatRuns(2, repeatRow("codex", "s2", "aa", zero))...), 0, 0},
		{"no session", repeatRuns(4, repeatRow("codex", "", "aa", zero)), 0, 0},
		{"nothing stored", repeatRuns(4, repeatRow("codex", "s1", "", zero)), 0, 0},
		{"unknown harness", repeatRuns(4, repeatRow(execwrap.HarnessUnknown, "s1", "aa", zero)), 0, 0},
		{"typed by the user", repeatRuns(4, with(base, func(e *execwrap.Event) { e.Entry = execwrap.EntryDirect })), 0, 0},
		{"retrieve is not a run", repeatRuns(4, with(base, func(e *execwrap.Event) { e.Passthrough = execwrap.PassthroughRetrieve })), 0, 0},
		{"MCP receipts are not repetition", repeatRuns(9, with(base, func(e *execwrap.Event) { e.Family = execwrap.FamilyMCPTool })), 0, 0},
		{"copies hours apart", []execwrap.Event{at(base, 5*time.Hour), at(base, 3*time.Hour), at(base, 0)}, 0, 0},
		{"two bursts add up", append(repeatRuns(3, at(base, 5*time.Hour)), repeatRuns(3, base)...), 4, 0},
		{"out of the window", repeatRuns(4, with(base, func(e *execwrap.Event) { e.TS = "2020-01-01T00:00:00Z" })), 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var repeats, failures int
			for _, f := range repeatFacts(tc.events, time.Now().Add(-24*time.Hour)) {
				repeats += f.Repeats
				failures += f.Failures
			}
			if repeats != tc.repeats || failures != tc.failures {
				t.Fatalf("repeats=%d failures=%d, want %d and %d", repeats, failures, tc.repeats, tc.failures)
			}
		})
	}
}

func TestRepeatStepWording(t *testing.T) {
	line := func(f accounting.RepeatFact) string {
		plan := accounting.RankNextSteps(accounting.NextStepsInput{Repeats: []accounting.RepeatFact{f}})
		if len(plan.Steps) == 0 {
			return ""
		}
		return nextStepLine(0, plan.Steps[0])
	}
	if got := line(accounting.RepeatFact{Harness: "cursor", Outputs: 1, Repeats: 4, Bytes: 4000}); got != "" {
		t.Errorf("shown under the floor: %s", got)
	}
	got := line(accounting.RepeatFact{Harness: "cursor", Outputs: 2, Repeats: 6, Bytes: 6144})
	if !strings.Contains(got, "cursor: 2 outputs came back unchanged 6 more times in the same session") || !strings.Contains(got, "6.0 KiB") || !strings.Contains(got, "not a promised saving") {
		t.Errorf("line = %s", got)
	}
	got = line(accounting.RepeatFact{Harness: "cursor", Outputs: 1, Repeats: 1, Bytes: 10, Failures: 1})
	if !strings.Contains(got, "1 of them from failing commands; change the approach") {
		t.Errorf("failure line = %s", got)
	}
}

func TestRepeatMeasure(t *testing.T) {
	now := time.Now()
	events := append(repeatRuns(4, repeatRow("kiro", "s1", "aa", execwrap.ExitClassZero)), repeatRow("kiro", "s1", "bb", execwrap.ExitClassZero), repeatRow("codex", "s1", "aa", execwrap.ExitClassZero))
	d := followData{exec: events}
	m, _ := d.measure(accounting.StepKey{ID: accounting.StepRepeatedOutput, Harness: "kiro"}, now.Add(-time.Hour), now.Add(time.Hour))
	if m.Units != 5 || m.Value != 3000 {
		t.Fatalf("measure = %+v, want 3000 bytes over 5 runs", m)
	}
}
