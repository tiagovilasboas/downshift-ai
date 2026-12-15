// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// TestCalibrationFeedsEveryTable: the same 4000 saved bytes are 1000 tokens
// with no calibration and 2000 at 2 bytes per token, in every token table.
func TestCalibrationFeedsEveryTable(t *testing.T) {
	ev := exec("s1", time.Hour, 4100, 100, true)
	ev.Harness, ev.Family = "claude-code", execwrap.Family("go_test")
	evs := []execwrap.Event{ev}
	retr := []execwrap.Retrieval{}
	cal := tokencalib.Calibration{BytesPerToken: 2, Steps: 40, Source: "claude-jsonl"}
	for _, tc := range []struct {
		name string
		cal  tokencalib.Calibration
		want int64
	}{{"not calibrated", tokencalib.Calibration{}, 1000}, {"calibrated", cal, 2000}} {
		scope := Scope{Kind: ScopeDays, Days: 7, Calibration: tc.cal}
		if got := ComputeWithRetrievals(nil, evs, retr, scope); got.Compactor.Tokens != tc.want || got.TokensSavedEstimate != tc.want {
			t.Errorf("%s: compute %d/%d, want %d", tc.name, got.Compactor.Tokens, got.TokensSavedEstimate, tc.want)
		}
		if rows := TokensByHarness(nil, evs, scope, nil); len(rows) != 1 || rows[0].CompactorAvoided != tc.want {
			t.Errorf("%s: by harness %+v", tc.name, rows)
		}
		d := BuildCompactionDetail(evs, nil, scope, time.Now())
		if len(d.Harnesses) != 1 || len(d.Harnesses[0].Families) != 1 || d.Harnesses[0].Families[0].AvoidedTokens != tc.want {
			t.Errorf("%s: detail %+v", tc.name, d.Harnesses)
		}
		rows := BuildPeriodsWithRetrievals(nil, evs, retr, PeriodOptions{Per: PerDay, Days: 7, Calibration: tc.cal, Now: time.Now()})
		var got int64
		for _, r := range rows {
			for _, h := range r.Harnesses {
				got += h.CompactionTokens
			}
		}
		if got != tc.want {
			t.Errorf("%s: periods %d, want %d", tc.name, got, tc.want)
		}
	}
}

// A repeated output has one content id. A full-log read charges the oldest
// run first, but the report window must reassign the read to the recent run.
func TestWindowedReadBackFeedsEveryNetTable(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	now := time.Now()
	const id = "aaaaaaaaaaaa"
	old, recent := exec("old", 10*24*time.Hour, 1000, 200, true), exec("new", time.Hour, 1000, 200, true)
	old.Kept, recent.Kept = id, id
	old.Harness, recent.Harness = "a", "b"
	execwrap.RecordRetrieval(id, "", 200, now)
	evs := execwrap.ApplyRetrievals([]execwrap.Event{old, recent}, map[string]int64{id: 200})
	scope := Scope{Kind: ScopeDays, Days: 7}
	if got := Compute(nil, evs, scope).Compactor.Tokens; got != 150 {
		t.Fatalf("headline = %d, want 150", got)
	}
	if rows := TokensByHarness(nil, evs, scope, nil); len(rows) != 1 || rows[0].CompactorAvoided != 150 {
		t.Errorf("by harness = %+v, want 150 net tokens", rows)
	}
	d := BuildCompactionDetail(evs, nil, scope, now)
	if got := d.Harnesses[0].Other.Top[0].NetSavedPct; got != 60 {
		t.Errorf("other net = %v%%, want 60%%", got)
	}
	if evs[1].RetrievedBytes != 0 {
		t.Fatal("the window changed the full log")
	}
}

func TestSessionSharesUnscopedReadBack(t *testing.T) {
	const id = "aaaaaaaaaaaa"
	first, second := exec("s1", 2*time.Hour, 1200, 200, true), exec("s2", time.Hour, 1200, 200, true)
	first.Kept, second.Kept = id, id
	evs := []execwrap.Event{first, second}
	reads := []execwrap.Retrieval{{Kept: id, Bytes: 1500}}
	for session, want := range map[string]int64{"s1": 1000, "s2": 500} {
		scope := Scope{Kind: ScopeSession, SessionHash: session}
		got := ComputeWithRetrievals(nil, evs, reads, scope).Compactor
		if got.RetrievedBytes != want || got.SavedBytes != 1000-want {
			t.Errorf("%s read back %d and saved %d, want %d and %d", session, got.RetrievedBytes, got.SavedBytes, want, 1000-want)
		}
	}
}
