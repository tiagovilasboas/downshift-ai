// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/mainwork"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

var followNow = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func atDay(d float64) string {
	return followNow.Add(time.Duration(d * 24 * float64(time.Hour))).Format(time.RFC3339Nano)
}

// chainData is n allowlisted commands on day d, skipped of them unwrapped.
func chainData(day float64, skipped, wrapped int) ([]execwrap.SkipEvent, []execwrap.Event) {
	var s []execwrap.SkipEvent
	var e []execwrap.Event
	for i := 0; i < skipped; i++ {
		s = append(s, execwrap.SkipEvent{TS: atDay(day), Reason: execwrap.SkipMetachar, Harness: "claude-code", Family: "go-test"})
	}
	for i := 0; i < wrapped; i++ {
		e = append(e, execwrap.Event{TS: atDay(day), Harness: "claude-code", Entry: execwrap.EntryHook, Compacted: true})
	}
	return s, e
}

type fakeTiers struct{}

func (fakeTiers) Lookup(_, id string) (string, int, bool) {
	if id == "fake-small" {
		return id, telemetry.TierRankSmall, true
	}
	return "", 0, false
}
func (fakeTiers) IsExactID(_, _ string) bool     { return false }
func (fakeTiers) GatewayTier(string) (int, bool) { return 0, false }

func TestFollowedMeasures(t *testing.T) {
	prev := telemetry.DirectionCatalog
	telemetry.DirectionCatalog = fakeTiers{}
	t.Cleanup(func() { telemetry.DirectionCatalog = prev })
	from, to := followNow.AddDate(0, 0, -7), followNow
	skips, exec := chainData(-1, 3, 7)
	_, outside := chainData(-9, 0, 50) // before the window
	exec = append(exec, outside...)
	exec = append(exec,
		execwrap.Event{TS: atDay(-2), Harness: "claude-code", Entry: execwrap.EntryHook, RawBytes: 9000, EmittedBytes: 9000, Passthrough: execwrap.PassthroughUnrecognized},
		execwrap.Event{TS: atDay(-2), Harness: "claude-code", Entry: execwrap.EntryDirect, RawBytes: 9000, EmittedBytes: 9000}, // typed by hand
		execwrap.Event{TS: atDay(-2), Harness: "codex", Entry: execwrap.EntryHook, RawBytes: 9000, EmittedBytes: 9000})
	sess := func(day float64, sub bool, builtin, mcp int) fixedcontext.Session {
		return fixedcontext.Session{Start: followNow.Add(time.Duration(day * 24 * float64(time.Hour))), Subagent: sub, Tools: []fixedcontext.ToolDef{{Name: "Read"}},
			Parts: []fixedcontext.Part{{Kind: fixedcontext.KindBuiltinTools, Chars: builtin}, {Kind: fixedcontext.KindMCPTools, Owner: "zebra", Chars: mcp}, {Kind: fixedcontext.KindMCPTools, Owner: "other", Chars: 7}}}
	}
	usage := func(agent, effort string) telemetry.Event {
		return telemetry.Event{Timestamp: atDay(-1), Harness: "claude-code", Outcome: telemetry.OutcomeUsage, AgentHash: agent, FinalEffort: effort, ToModel: "fake-small"}
	}
	d := followData{
		skips: skips, exec: exec,
		fixed: map[string]fixedSessionsRatio{"claude-code": {ratio: 4, sessions: []fixedcontext.Session{
			sess(-1, false, 1000, 300), sess(-2, false, 3000, 0), sess(-1, true, 99999, 99999), sess(-10, false, 99999, 99999)}}},
		main: []mainwork.Record{
			{TS: atDay(-1), Harness: "claude-code", Category: string(core.CategoryRead), Session: "s1", Tier: core.TierFrontier.String()},
			{TS: atDay(-1), Harness: "claude-code", Category: string(core.CategoryRead), Session: "s2"},
			{TS: atDay(-1), Harness: "claude-code", Category: string(core.CategoryRead), Session: "s2", Tier: core.TierFrontier.String()},
		},
		events: []telemetry.Event{usage("a", "high"), usage("b", "low"), usage("c", "medium"), usage("d", "low")},
	}
	tests := []struct {
		key   accounting.StepKey
		want  accounting.StepMeasure
		ratio float64
	}{
		{accounting.StepKey{ID: accounting.StepShellChains, Harness: "claude-code"}, accounting.StepMeasure{Value: 3, Units: 11}, 0},
		{accounting.StepKey{ID: accounting.StepUncutOutput, Harness: "claude-code"}, accounting.StepMeasure{Value: 9000, Units: 8}, 0},
		{accounting.StepKey{ID: accounting.StepDenyUnusedTools, Harness: "claude-code"}, accounting.StepMeasure{Value: 4000, Units: 2}, 4},
		{accounting.StepKey{ID: accounting.StepUnusedMCP, Harness: "claude-code", Subject: accounting.SubjectHash("zebra")}, accounting.StepMeasure{Value: 300, Units: 2}, 4},
		{accounting.StepKey{ID: accounting.StepMainWork, Harness: "claude-code"}, accounting.StepMeasure{Value: 2, Units: 2}, 0},
		{accounting.StepKey{ID: accounting.StepEffort, Harness: "claude-code"}, accounting.StepMeasure{Value: 2, Units: 4}, 0},
		{accounting.StepKey{ID: accounting.StepShellChains, Harness: "codex"}, accounting.StepMeasure{Units: 1}, 0},
	}
	for _, tc := range tests {
		t.Run(tc.key.ID+"/"+tc.key.Harness, func(t *testing.T) {
			got, ratio := d.measure(tc.key, from, to)
			if got != tc.want || ratio != tc.ratio {
				t.Errorf("got %+v ratio %v, want %+v ratio %v", got, ratio, tc.want, tc.ratio)
			}
		})
	}
}

// TestTrackFollowedStepsLifecycle drives reports on a fake clock: the step is
// shown, stays pending while the fixed window still holds its condition, is
// followed after a clean, busy week, and the after window fills.
func TestTrackFollowedStepsLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), accounting.FollowedStepsFile)
	chainIn := accounting.NextStepsInput{ShellChains: []accounting.ShellChainFact{{Harness: "claude-code", Calls: 30}}}
	none := accounting.NextStepsInput{}
	skips, exec := chainData(-3, 30, 70)
	d := followData{skips: skips, exec: exec}
	report := func(in accounting.NextStepsInput, days int, at time.Time) []accounting.FollowedStep {
		return trackFollowedSteps(path, in, accounting.RankNextSteps(in), d, days, at)
	}

	if got := report(chainIn, 30, followNow); len(got) != 0 {
		t.Fatalf("a shown step is not followed yet: %+v", got)
	}
	if got := report(none, 1, followNow.AddDate(0, 0, 6)); len(got) != 0 {
		t.Fatalf("a short window must judge nothing followed: %+v", got)
	}
	if got := report(none, 30, followNow.AddDate(0, 0, 2)); len(got) != 0 {
		t.Fatalf("the fixed window still holds the chains: the step is pending, got %+v", got)
	}
	s1, e1 := chainData(5, 0, 50) // a clean, busy stretch
	d.skips, d.exec = append(d.skips, s1...), append(d.exec, e1...)
	got := report(none, 30, followNow.AddDate(0, 0, 6))
	if len(got) != 1 || got[0].Status != accounting.FollowedTooLittle || got[0].Followed != "2026-12-07" || got[0].BeforeUnits != 100 {
		t.Fatalf("clean busy week: want followed with too little data after, got %+v", got)
	}
	s2, e2 := chainData(8, 0, 100)
	d.skips, d.exec = append(d.skips, s2...), append(d.exec, e2...)
	got = report(none, 30, followNow.AddDate(0, 0, 14))
	if len(got) != 1 || got[0].Status != accounting.FollowedMeasured || got[0].Before != 30 || got[0].After != 0 || got[0].AfterDays != 7 {
		t.Fatalf("genuine drop: want 30 → 0 per 100 commands, got %+v", got)
	}
	s3, e3 := chainData(14.5, 25, 5)
	d.skips, d.exec = append(d.skips, s3...), append(d.exec, e3...)
	if got := report(chainIn, 30, followNow.AddDate(0, 0, 15)); len(got) != 0 {
		t.Fatalf("a step that applies again is no longer followed: %+v", got)
	}
}

// TestTrackFollowedStepsFixedWindow: whether a step stopped applying is
// judged on the fixed 7-day window with enough activity, never on --days.
func TestTrackFollowedStepsFixedWindow(t *testing.T) {
	chainIn := accounting.NextStepsInput{ShellChains: []accounting.ShellChainFact{{Harness: "claude-code", Calls: 30}}}
	none := accounting.NextStepsInput{}
	shownSkips, shownExec := chainData(-1, 30, 70)
	tests := []struct {
		name         string
		day          float64 // the second report, days after the first
		extraDay     float64 // when the extra commands ran
		skipped      int
		wrapped      int
		in           accounting.NextStepsInput
		days         int
		wantFollowed bool
	}{
		{"chains still in the fixed window, short --days: pending", 3, 2, 4, 40, none, 7, false},
		{"chains still in the fixed window, long --days: pending", 3, 2, 4, 40, chainIn, 90, false},
		{"chains still in the fixed window, all days: pending", 3, 2, 4, 40, none, 0, false},
		{"clean busy week, --days still sees old chains: followed", 9, 7, 0, 40, chainIn, 30, true},
		{"clean busy week, short --days: followed", 9, 7, 0, 40, none, 7, true},
		{"clean quiet week: pending", 9, 7, 0, 3, none, 30, false},
		{"no activity at all: pending", 9, 7, 0, 0, none, 30, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), accounting.FollowedStepsFile)
			d := followData{skips: shownSkips, exec: shownExec}
			trackFollowedSteps(path, chainIn, accounting.RankNextSteps(chainIn), d, 30, followNow)
			s, e := chainData(tc.extraDay, tc.skipped, tc.wrapped)
			d.skips, d.exec = append(append([]execwrap.SkipEvent(nil), shownSkips...), s...), append(append([]execwrap.Event(nil), shownExec...), e...)
			at := followNow.Add(time.Duration(tc.day * 24 * float64(time.Hour)))
			got := trackFollowedSteps(path, tc.in, accounting.RankNextSteps(tc.in), d, tc.days, at)
			if (len(got) == 1) != tc.wantFollowed {
				t.Errorf("followed = %+v, want followed %v", got, tc.wantFollowed)
			}
			if recs := accounting.LoadStepRecords(path); len(recs) != 1 {
				t.Errorf("the record must stay (pending or followed): %+v", recs)
			}
		})
	}
}

// TestTrackFollowedStepsRefreshesBefore: a step shown weeks ago and still
// applying is measured against the latest window, not the first one.
func TestTrackFollowedStepsRefreshesBefore(t *testing.T) {
	path := filepath.Join(t.TempDir(), accounting.FollowedStepsFile)
	chainIn := accounting.NextStepsInput{ShellChains: []accounting.ShellChainFact{{Harness: "claude-code", Calls: 80}}}
	none := accounting.NextStepsInput{}
	old, oldExec := chainData(-1, 80, 20) // 80 per 100 when first shown
	d := followData{skips: old, exec: oldExec}
	trackFollowedSteps(path, chainIn, accounting.RankNextSteps(chainIn), d, 30, followNow)
	s, e := chainData(20, 25, 75) // three weeks on: 25 per 100, still applying
	d.skips, d.exec = append(d.skips, s...), append(d.exec, e...)
	trackFollowedSteps(path, chainIn, accounting.RankNextSteps(chainIn), d, 30, followNow.AddDate(0, 0, 21))
	s, e = chainData(23, 0, 100)
	d.skips, d.exec = append(d.skips, s...), append(d.exec, e...)
	trackFollowedSteps(path, none, accounting.RankNextSteps(none), d, 30, followNow.AddDate(0, 0, 28))
	s, e = chainData(30, 0, 100)
	d.skips, d.exec = append(d.skips, s...), append(d.exec, e...)
	got := trackFollowedSteps(path, none, accounting.RankNextSteps(none), d, 30, followNow.AddDate(0, 0, 36))
	if len(got) != 1 || got[0].Status != accounting.FollowedMeasured || got[0].Before != 25 || got[0].After != 0 {
		t.Fatalf("want the refreshed before (25 per 100), not the first (80): %+v", got)
	}
}

func TestTrackFollowedStepsPartialJudgesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), accounting.FollowedStepsFile)
	chainIn := accounting.NextStepsInput{ShellChains: []accounting.ShellChainFact{{Harness: "claude-code", Calls: 30}}}
	skips, exec := chainData(-3, 30, 70)
	d := followData{skips: skips, exec: exec}
	trackFollowedSteps(path, chainIn, accounting.RankNextSteps(chainIn), d, 30, followNow)
	partial := accounting.NextStepsInput{Partial: true}
	if got := trackFollowedSteps(path, partial, accounting.RankNextSteps(partial), d, 30, followNow.AddDate(0, 0, 2)); len(got) != 0 {
		t.Errorf("a partial read must not mark a step followed: %+v", got)
	}
}

func TestFollowedStepsInReport(t *testing.T) {
	whyFixtureEnv(t)
	path, err := accounting.FollowedStepsPath()
	if err != nil {
		t.Fatal(err)
	}
	shown := time.Now().AddDate(0, 0, -3)
	rec := accounting.StepRecord{StepKey: accounting.StepKey{ID: accounting.StepShellChains, Harness: "claude-code"},
		ShownAt: shown.Unix(), WindowSecs: int64(followedWindow / time.Second), Before: accounting.StepMeasure{Value: 30, Units: 100}, FollowedAt: shown.Add(time.Hour).Unix()}
	if err := accounting.SaveStepRecords(path, []accounting.StepRecord{rec}); err != nil {
		t.Fatal(err)
	}
	text := runReportOut(t, "--text")
	if !strings.Contains(text, "STEPS YOU FOLLOWED (") || !strings.Contains(text, "   1. claude-code: run test, build and git commands outside pipes and chains") ||
		!strings.Contains(text, "too little data (100 commands before, 0 after; needs 20 each)") {
		t.Errorf("text report lacks the followed block:\n%s", text)
	}
	md := runReportOut(t)
	if !strings.Contains(md, "## Steps you followed\n\nA step the report showed") {
		t.Errorf("markdown lacks the followed block:\n%s", md)
	}
	var out struct {
		Followed []accounting.FollowedStep `json:"followed_steps"`
	}
	if err := json.Unmarshal([]byte(runReportOut(t, "--json")), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Followed) != 1 || out.Followed[0].ID != accounting.StepShellChains || out.Followed[0].Status != accounting.FollowedTooLittle {
		t.Errorf("json followed_steps = %+v", out.Followed)
	}
	got, _, rc := sessionCmd(t)
	if rc != 0 || strings.Contains(got, accounting.FollowedTitle) || strings.Contains(strings.ToUpper(got), "STEPS YOU FOLLOWED") {
		t.Errorf("session must not show the followed block (rc=%d):\n%s", rc, got)
	}
}
