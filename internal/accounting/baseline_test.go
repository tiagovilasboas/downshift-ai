// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// TestBaselineSurfacesAgree: on a mixed log every surface reports the same
// capped total for a harness with a known shell limit, direct runs in that
// harness are capped too, post-run Read rows stay unadjusted, and the uncapped
// figure is the old total.
func TestBaselineSurfacesAgree(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	caps := execwrap.OutputCaps{"h": {execwrap.DeliveryShell: {
		Success: execwrap.OutputLimit{InlineBytes: 30000, OverflowBytes: 2000},
		Failure: execwrap.OutputLimit{InlineBytes: 10000, OverflowBytes: 10000},
	}}}
	ok := execwrap.ExitClassZero
	evs := execwrap.ApplyOutputCaps([]execwrap.Event{
		{TS: ts, Entry: execwrap.EntryHook, Session: "s1", Harness: "h", Family: execwrap.FamilyGoTest, ExitClass: ok, RawBytes: 100000, EmittedBytes: 500, Compacted: true},
		{TS: ts, Entry: execwrap.EntryHook, Session: "s1", Harness: "h", Family: execwrap.FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 400, Compacted: true},
		{TS: ts, Entry: execwrap.EntryHook, Session: "s1", Harness: "h", Family: execwrap.FamilyGitDiff, ExitClass: ok, RawBytes: 90000, EmittedBytes: 6000, Compacted: true},
		{TS: ts, Entry: execwrap.EntryPostToolUse, Session: "s1", Harness: "h", Family: execwrap.FamilyReadTool, ExitClass: ok, RawBytes: 80000, EmittedBytes: 1000, Compacted: true},
		{TS: ts, Entry: execwrap.EntryAddedNudge, Session: "s1", Harness: "h", Family: "other", ExitClass: ok, Passthrough: execwrap.PassthroughAdded, AddedBytes: 200},
		{TS: ts, Entry: execwrap.EntryDirect, Harness: "h", Family: execwrap.FamilyGoTest, ExitClass: ok, RawBytes: 100000, EmittedBytes: 500, Compacted: true},
	}, caps)
	// Hook side: 1,500 + 19,600 - 4,000 (emitted 6,000 above the 2,000 preview)
	// + 79,000 (Read, unadjusted) - 200 added. Uncapped: 99,500 + 19,600 + 84,000 + 79,000 - 200.
	const wantSaved, wantUncapped = int64(1500 + 19600 - 4000 + 79000 - 200), int64(99500 + 19600 + 84000 + 79000 - 200)
	scope := Scope{Kind: ScopeAll}
	// The headline adds the direct run (1,500 capped, 99,500 uncapped); the
	// harness "h" rows below stay hook-side only.
	const wantAll, wantAllUncapped = wantSaved + 1500, wantUncapped + 99500
	n := Compute(nil, evs, scope)
	if n.Compactor.SavedBytes != wantAll || n.Compactor.UncappedSavedBytes != wantAllUncapped {
		t.Fatalf("Compute saved %d uncapped %d, want %d and %d", n.Compactor.SavedBytes, n.Compactor.UncappedSavedBytes, wantAll, wantAllUncapped)
	}
	if n.Direct.SavedBytes != 1500 || n.Direct.UncappedSavedBytes != 99500 {
		t.Errorf("direct saved %d uncapped %d, want 1500 and 99500", n.Direct.SavedBytes, n.Direct.UncappedSavedBytes)
	}
	if n.Compactor.OverBaselineRuns != 1 || n.Compactor.CappedRuns != 3 {
		t.Errorf("over baseline %d capped %d, want 1 and 3", n.Compactor.OverBaselineRuns, n.Compactor.CappedRuns)
	}
	if got := ByHarness(nil, evs, scope)["h"].Compactor.SavedBytes; got != wantSaved {
		t.Errorf("ByHarness saved %d, want %d", got, wantSaved)
	}
	var detail int64
	for _, h := range BuildCompactionDetail(evs, nil, scope, now).Harnesses {
		if h.Harness == "h" {
			for _, f := range h.Families {
				detail += f.CutBytes
			}
		}
	}
	// The detail is the gross cut: added context (200) and the bytes over the
	// default (4,000) are netted in the totals only.
	if detail != wantSaved+200+4000 {
		t.Errorf("BuildCompactionDetail gross cut %d, want %d", detail, wantSaved+200+4000)
	}
	cal := scope.Calibration
	for _, r := range TokensByHarness(nil, evs, scope, nil) {
		if r.Harness == "h" && r.CompactorAvoided != cal.Tokens(wantSaved) {
			t.Errorf("TokensByHarness %d, want %d", r.CompactorAvoided, cal.Tokens(wantSaved))
		}
	}
	rows := BuildPeriods(nil, evs, PeriodOptions{Per: PerDay, Now: now})
	if len(rows) != 1 {
		t.Fatalf("periods rows %d, want 1", len(rows))
	}
	for _, c := range rows[0].Harnesses {
		if c.Harness == "h" && c.CompactionTokens != cal.Tokens(wantSaved) {
			t.Errorf("BuildPeriods %d, want %d", c.CompactionTokens, cal.Tokens(wantSaved))
		}
	}
	if n.TokensSavedEstimate != cal.Tokens(wantAll) {
		t.Errorf("headline tokens %d, want %d", n.TokensSavedEstimate, cal.Tokens(wantAll))
	}
}
