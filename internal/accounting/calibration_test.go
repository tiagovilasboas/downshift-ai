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
