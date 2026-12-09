// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import "testing"

func TestSummarizeCalibration(t *testing.T) {
	fresh := logged(2150, 4300, 0, 3000, 64500, 60000) // ratio 2.15
	resumed := logged(2150, 4300, 0, 1000, 64500, 60000)
	resumed.Fresh = false                     // would read 6.45 chars per token; must not vote
	low := logged(2000, 1000, 0, 3000, 0, 1)  // ratio 1.0, below the band
	high := logged(6000, 4000, 0, 1000, 0, 1) // ratio 10, above the band
	edge := logged(1500, 0, 0, 1000, 0, 1)    // exactly 1.5, inside
	tests := []struct {
		name       string
		in         []Session
		calibrated int
		ratio      float64
		perTurn    int64
		chars      int64
	}{
		{name: "non-fresh session is priced but does not vote", in: []Session{fresh, resumed}, calibrated: 1, ratio: 2.15, perTurn: 3000, chars: 6450},
		{name: "below band does not vote", in: []Session{low, fresh}, calibrated: 1, ratio: 2.15, perTurn: 2198, chars: 4725},
		{name: "above band does not vote", in: []Session{high, fresh}, calibrated: 1, ratio: 2.15, perTurn: 3826, chars: 8225},
		{name: "band edge counts", in: []Session{edge}, calibrated: 1, ratio: 1.5, perTurn: 1000, chars: 1500},
		{name: "nobody calibrates: characters only", in: []Session{resumed, low, high}, calibrated: 0, ratio: 0, perTurn: 0, chars: 6450},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Summarize(tc.in)
			if got.Calibrated != tc.calibrated || !near(got.CharsPerToken, tc.ratio) || got.PerTurnTokens != tc.perTurn || got.PerTurnChars != tc.chars {
				t.Fatalf("got %+v", got)
			}
			if tc.calibrated == 0 && (len(got.ByKind) != 0 || got.ShareOfInput != 0 || got.ByKindChars[KindSystem] == 0) {
				t.Fatalf("uncalibrated must keep characters and invent no tokens: %+v", got)
			}
		})
	}
}
