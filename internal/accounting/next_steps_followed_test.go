// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var followT0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

const week = 7 * 24 * time.Hour

func keyOf(id, harness string) StepKey { return StepKey{ID: id, Harness: harness} }

func TestUpdateStepRecords(t *testing.T) {
	chain := keyOf(StepShellChains, "claude-code")
	mcpA := StepKey{ID: StepUnusedMCP, Harness: "claude-code", Subject: SubjectHash("a")}
	wk := int64(week / time.Second)
	before := StepMeasure{Value: 30, Units: 100}
	busy := StepMeasure{Value: 0, Units: 50} // a clean week with enough commands
	quiet := StepMeasure{Value: 0, Units: 3} // under the 20 commands the step needs
	shownRec := StepRecord{StepKey: chain, ShownAt: followT0.Unix(), WindowSecs: wk, Before: before, BeforeAt: followT0.Unix()}
	followed := shownRec
	followed.FollowedAt = followT0.Add(48 * time.Hour).Unix()
	later := followT0.Add(72 * time.Hour)
	refreshed := shownRec
	refreshed.Before, refreshed.BeforeAt = StepMeasure{Value: 12, Units: 80}, later.Unix()
	legacy := StepRecord{StepKey: chain, ShownAt: followT0.Unix(), WindowSecs: wk, Before: before} // no before_at: an older file
	staleAt := followT0.Add(15 * 24 * time.Hour)
	on := map[StepKey]bool{chain: true}
	tests := []struct {
		name    string
		prev    []StepRecord
		shown   []StepKey
		applies map[StepKey]bool
		latest  StepMeasure
		now     time.Time
		want    []StepRecord
	}{
		{"shown step is recorded with its before metric", nil, []StepKey{chain}, on, before, followT0, []StepRecord{shownRec}},
		{"shown step with no units is not recorded", nil, []StepKey{chain}, on, StepMeasure{}, followT0, nil},
		{"shown step that no longer applies over the fixed window is not recorded", nil, []StepKey{chain}, nil, before, followT0, nil},
		{"stale before is refreshed while the step applies", []StepRecord{shownRec}, []StepKey{chain}, on, StepMeasure{Value: 12, Units: 80}, later, []StepRecord{refreshed}},
		{"applying with no activity keeps the last before", []StepRecord{shownRec}, nil, on, StepMeasure{}, later, []StepRecord{shownRec}},
		{"condition gone with enough activity marks followed now", []StepRecord{shownRec}, nil, nil, busy, followT0.Add(48 * time.Hour), []StepRecord{followed}},
		{"quiet week stays pending", []StepRecord{shownRec}, nil, nil, quiet, later, []StepRecord{shownRec}},
		{"pending with a before older than the bound leaves", []StepRecord{shownRec}, nil, nil, busy, staleAt, nil},
		{"older file without before_at ages from shown_at", []StepRecord{legacy}, nil, nil, busy, staleAt, nil},
		{"followed stays followed", []StepRecord{followed}, nil, nil, busy, later, []StepRecord{followed}},
		{"applying again drops the followed record and records afresh", []StepRecord{followed}, []StepKey{chain}, on, before, later,
			[]StepRecord{{StepKey: chain, ShownAt: later.Unix(), WindowSecs: wk, Before: before, BeforeAt: later.Unix()}}},
		{"followed long ago leaves", []StepRecord{followed}, nil, nil, busy, followT0.Add(100 * 24 * time.Hour), nil},
		{"another MCP server applying does not keep this one", []StepRecord{{StepKey: mcpA, ShownAt: followT0.Unix(), Before: before}}, nil,
			map[StepKey]bool{{ID: StepUnusedMCP, Harness: "claude-code", Subject: SubjectHash("b")}: true}, StepMeasure{Units: 6}, later,
			[]StepRecord{{StepKey: mcpA, ShownAt: followT0.Unix(), Before: before, FollowedAt: later.Unix()}}},
		{"duplicate records collapse", []StepRecord{shownRec, shownRec}, nil, on, StepMeasure{}, later, []StepRecord{shownRec}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cur := StepsNow{Shown: tc.shown, Applies: tc.applies, Latest: func(StepKey) StepMeasure { return tc.latest }}
			got := UpdateStepRecords(tc.prev, cur, tc.now, week)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("[%d] got %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestAfterWindow(t *testing.T) {
	r := StepRecord{ShownAt: followT0.Unix(), WindowSecs: int64(week / time.Second), FollowedAt: followT0.Add(24 * time.Hour).Unix()}
	from, to := r.AfterWindow(followT0.Add(4 * 24 * time.Hour))
	if !from.Equal(followT0.Add(24*time.Hour)) || !to.Equal(followT0.Add(4*24*time.Hour)) {
		t.Errorf("filling window = %v..%v", from, to)
	}
	_, to = r.AfterWindow(followT0.Add(30 * 24 * time.Hour))
	if !to.Equal(followT0.Add(8 * 24 * time.Hour)) {
		t.Errorf("full window must stop at an equal length: %v", to)
	}
}

func followedRec(id, harness string, shownDay, followedDay int, before StepMeasure) StepRecord {
	return StepRecord{StepKey: keyOf(id, harness), ShownAt: followT0.AddDate(0, 0, shownDay).Unix(), WindowSecs: int64(week / time.Second),
		Before: before, FollowedAt: followT0.AddDate(0, 0, followedDay).Unix()}
}

func TestJudgeFollowed(t *testing.T) {
	now := followT0.AddDate(0, 0, 20)
	tests := []struct {
		name   string
		recs   []StepRecord
		after  StepMeasure
		ratio  float64
		status string
		before float64
		aft    float64
		kind   string
		with   string
	}{
		{"tools in estimated tokens per turn", []StepRecord{followedRec(StepDenyUnusedTools, "claude-code", 0, 2, StepMeasure{Value: 40000, Units: 10})},
			StepMeasure{Value: 12000, Units: 6}, 4, FollowedMeasured, 1000, 500, KindTokens, ""},
		{"tools without a ratio stay characters", []StepRecord{followedRec(StepDenyUnusedTools, "claude-code", 0, 2, StepMeasure{Value: 40000, Units: 10})},
			StepMeasure{Value: 12000, Units: 6}, 0, FollowedMeasured, 4000, 2000, KindUnmeasured, ""},
		{"shell chains per 100 commands", []StepRecord{followedRec(StepShellChains, "codex", 0, 1, StepMeasure{Value: 30, Units: 120})},
			StepMeasure{Value: 2, Units: 100}, 0, FollowedMeasured, 25, 2, KindUnmeasured, ""},
		{"main work is quota", []StepRecord{followedRec(StepMainWork, "claude-code", 0, 1, StepMeasure{Value: 50, Units: 5})},
			StepMeasure{Value: 10, Units: 5}, 0, FollowedMeasured, 10, 2, KindQuota, ""},
		{"too few units after", []StepRecord{followedRec(StepUncutOutput, "claude-code", 0, 1, StepMeasure{Value: 1 << 20, Units: 40})},
			StepMeasure{Value: 0, Units: 3}, 0, FollowedTooLittle, 0, 0, KindUnmeasured, ""},
		{"too few units before", []StepRecord{followedRec(StepEffort, "claude-code", 0, 1, StepMeasure{Value: 2, Units: 4})},
			StepMeasure{Value: 0, Units: 30}, 0, FollowedTooLittle, 0, 0, KindUnmeasured, ""},
		{"same area, overlapping periods: not attributable", []StepRecord{
			followedRec(StepUncutOutput, "claude-code", 0, 3, StepMeasure{Value: 1 << 20, Units: 40}),
			followedRec(StepShellChains, "claude-code", 2, 4, StepMeasure{Value: 30, Units: 100})},
			StepMeasure{Value: 0, Units: 40}, 0, FollowedNotAttributable, 0, 0, KindUnmeasured, StepShellChains},
		{"same area, apart in time: measured", []StepRecord{
			followedRec(StepUncutOutput, "claude-code", 0, 3, StepMeasure{Value: 4000, Units: 40}),
			followedRec(StepShellChains, "claude-code", 5, 6, StepMeasure{Value: 30, Units: 100})},
			StepMeasure{Value: 0, Units: 40}, 0, FollowedMeasured, 100, 0, KindUnmeasured, ""},
		{"another harness does not interfere", []StepRecord{
			followedRec(StepUncutOutput, "claude-code", 0, 3, StepMeasure{Value: 4000, Units: 40}),
			followedRec(StepShellChains, "codex", 0, 3, StepMeasure{Value: 30, Units: 100})},
			StepMeasure{Value: 0, Units: 40}, 0, FollowedMeasured, 100, 0, KindUnmeasured, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := JudgeFollowed(tc.recs, func(StepRecord) (StepMeasure, float64) { return tc.after, tc.ratio }, now)
			var f FollowedStep
			for _, g := range got {
				if g.ID == tc.recs[0].ID && g.Harness == tc.recs[0].Harness {
					f = g
				}
			}
			if f.Status != tc.status || f.Before != tc.before || f.After != tc.aft || f.Kind != tc.kind || f.ChangedWith != tc.with {
				t.Errorf("got %+v", f)
			}
		})
	}
}

func TestJudgeFollowedOrderAndSkip(t *testing.T) {
	recs := []StepRecord{
		followedRec(StepMainWork, "claude-code", 0, 1, StepMeasure{Value: 1, Units: 9}),
		{StepKey: keyOf(StepEffort, "claude-code"), ShownAt: followT0.Unix(), Before: StepMeasure{Value: 1, Units: 20}}, // still applies
		followedRec(StepDenyUnusedTools, "codex", 0, 5, StepMeasure{Value: 1, Units: 9}),
	}
	got := JudgeFollowed(recs, func(StepRecord) (StepMeasure, float64) { return StepMeasure{}, 0 }, followT0.AddDate(0, 0, 9))
	if len(got) != 2 || got[0].ID != StepDenyUnusedTools || got[1].ID != StepMainWork {
		t.Fatalf("want the two followed, newest first: %+v", got)
	}
	if got[0].AfterDays != 4 || got[0].WindowDays != 7 || got[0].Followed != "2026-12-06" || got[0].Shown != "2026-12-01" {
		t.Errorf("dates and days: %+v", got[0])
	}
	if empty := JudgeFollowed(nil, nil, followT0); empty == nil || len(empty) != 0 {
		t.Errorf("no record must judge to an empty list, got %#v", empty)
	}
}

func TestFollowedStepLine(t *testing.T) {
	base := FollowedStep{ID: StepDenyUnusedTools, Harness: "claude-code", Step: "deny the unused built-in tools", Shown: "2026-12-01", Followed: "2026-12-03",
		Per: "sessions", BeforeUnits: 10, AfterUnits: 6, MinUnits: 5, WindowDays: 7, AfterDays: 4.5}
	measured := base
	measured.Status, measured.Kind, measured.Unit, measured.Before, measured.After = FollowedMeasured, KindTokens, "cache-read tokens per turn", 4100, 1200
	flat := base
	flat.ID, flat.Status, flat.Kind, flat.Unit, flat.Before, flat.After = StepShellChains, FollowedMeasured, KindUnmeasured, "unwrapped per 100 allowlisted commands", 5, 5
	little := base
	little.Status = FollowedTooLittle
	notAttr := base
	notAttr.ID, notAttr.Status, notAttr.ChangedWith = StepUncutOutput, FollowedNotAttributable, StepShellChains
	tests := []struct {
		f    FollowedStep
		want []string
		not  []string
	}{
		{measured, []string{"1. claude-code: deny the unused built-in tools (shown 2026-12-01, stopped applying 2026-12-03)", "≈4.1k → ≈1.2k cache-read tokens per turn, estimated here", "10 sessions before and 6 after (7 days before, 4.5 after)", "kind tokens."}, []string{"no drop"}},
		{flat, []string{"5.0 → 5.0 unwrapped per 100 allowlisted commands, measured here", "; no drop; kind unmeasured."}, nil},
		{little, []string{"too little data (10 sessions before, 6 after; needs 5 each)."}, []string{"→"}},
		{notAttr, []string{"not attributable, the unwrapped-shell-chains step stopped applying in the same period."}, []string{"→"}},
	}
	for _, tc := range tests {
		got := FollowedStepLine(0, tc.f)
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("line %q lacks %q", got, w)
			}
		}
		for _, n := range tc.not {
			if strings.Contains(got, n) {
				t.Errorf("line %q must not hold %q", got, n)
			}
		}
	}
}

func TestStepRecordsStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", FollowedStepsFile)
	if got := LoadStepRecords(path); got != nil {
		t.Fatalf("missing file must be empty: %+v", got)
	}
	recs := []StepRecord{followedRec(StepUnusedMCP, "claude-code", 0, 1, StepMeasure{Value: 3, Units: 9})}
	recs[0].Subject = SubjectHash("zebra-mcp")
	if err := SaveStepRecords(path, recs); err != nil {
		t.Fatal(err)
	}
	got := LoadStepRecords(path)
	if len(got) != 1 || got[0] != recs[0] {
		t.Errorf("round trip = %+v", got)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "zebra") {
		t.Errorf("the file must hold the hash, never the name: %s", raw)
	}
	if err := os.WriteFile(path, []byte(`{"version":99,"steps":[{"id":"x"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := LoadStepRecords(path); got != nil {
		t.Errorf("another version must read as empty: %+v", got)
	}
}

// Version 1 measured the uncut output with the runs kept whole on purpose in it:
// against that number the new, smaller one would read as a step the user
// followed, so the records start again.
func TestLoadStepRecordsStartsAgainAfterVersion1(t *testing.T) {
	path := filepath.Join(t.TempDir(), FollowedStepsFile)
	old := `{"version":1,"steps":[{"id":"` + string(StepUncutOutput) + `","harness":"claude-code","shown_at":1}]}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := LoadStepRecords(path); got != nil {
		t.Errorf("records = %+v, want none", got)
	}
}
