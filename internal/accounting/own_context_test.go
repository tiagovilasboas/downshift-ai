// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

func ownSession(start time.Time, turns int, sub, logged bool, ownChars int) fixedcontext.Session {
	s := fixedcontext.Session{Start: start, Turns: turns, Subagent: sub, Logged: logged}
	s.Parts = []fixedcontext.Part{{Kind: fixedcontext.KindSystem, Chars: 5000}}
	if ownChars > 0 {
		s.Parts = append(s.Parts, fixedcontext.Part{Kind: fixedcontext.KindOwnTools, Owner: "downshift", Chars: ownChars})
	}
	return s
}

func TestEstimateOwnContext(t *testing.T) {
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	in, old := since.Add(48*time.Hour), since.Add(-48*time.Hour)
	calib := tokencalib.Calibration{BytesPerToken: 4}
	cases := []struct {
		name                   string
		sessions               []fixedcontext.Session
		trunc                  bool
		calib                  tokencalib.Calibration
		chars, tok, perTurnTok int64
		turns, nsess           int
		wantTrunc              bool
	}{
		{"median size times turns, subagent and old session left out",
			[]fixedcontext.Session{
				ownSession(in, 10, false, true, 400),
				ownSession(in, 5, false, true, 800),
				ownSession(in, 7, false, true, 1200),
				ownSession(in, 9, true, true, 9000),
				ownSession(old, 9, false, true, 9000),
			}, false, calib, 800 * 22, 4400, 200, 22, 3, false},
		{"sessions without own tools add nothing",
			[]fixedcontext.Session{
				ownSession(in, 10, false, true, 0),
				ownSession(in, 4, false, true, 400),
				ownSession(in, 3, false, false, 400),
			}, false, calib, 400 * 4, 400, 100, 4, 1, false},
		{"truncated read is flagged as a lower bound",
			[]fixedcontext.Session{ownSession(in, 2, false, true, 400)},
			true, calib, 800, 200, 100, 2, 1, true},
		{"no calibrated ratio keeps characters only",
			[]fixedcontext.Session{ownSession(in, 2, false, true, 400)},
			false, tokencalib.Calibration{}, 800, 0, 0, 2, 1, false},
		{"zero turns gives nothing",
			[]fixedcontext.Session{ownSession(in, 0, false, true, 400)},
			false, calib, 0, 0, 0, 0, 0, false},
		{"no own tools anywhere gives nothing",
			[]fixedcontext.Session{ownSession(in, 5, false, true, 0)},
			false, calib, 0, 0, 0, 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := EstimateOwnContext(OwnContextInput{Harness: "h", Sessions: c.sessions, Since: since, Calibration: c.calib, Truncated: c.trunc})
			if !e.Estimated || e.Chars != c.chars || e.CacheReadTokens != c.tok || e.PerTurnTokens != c.perTurnTok ||
				e.Turns != c.turns || e.Sessions != c.nsess || e.Truncated != c.wantTrunc {
				t.Fatalf("got %+v, want chars %d tokens %d per-turn %d turns %d sessions %d trunc %v",
					e, c.chars, c.tok, c.perTurnTok, c.turns, c.nsess, c.wantTrunc)
			}
		})
	}
}
