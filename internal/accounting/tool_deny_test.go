// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

func denySession(start time.Time, turns int, sub bool, tools ...fixedcontext.ToolDef) fixedcontext.Session {
	return fixedcontext.Session{Start: start, Turns: turns, Subagent: sub, Tools: tools}
}

func tool(name string, chars int) fixedcontext.ToolDef {
	return fixedcontext.ToolDef{Name: name, Chars: chars}
}

func TestEstimateToolDeny(t *testing.T) {
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	in, old := since.Add(48*time.Hour), since.Add(-48*time.Hour)
	denyAll := func(fixedcontext.Session) map[string]bool {
		return map[string]bool{"WebFetch": true, "NotebookEdit": true}
	}
	calib := tokencalib.Calibration{BytesPerToken: 4}
	cases := []struct {
		name      string
		sessions  []fixedcontext.Session
		denied    func(fixedcontext.Session) map[string]bool
		wantChars int64
		wantTok   int64
		wantTurns int
		wantSess  int
		wantTools string
	}{
		{"sized from an older session, priced per turn",
			[]fixedcontext.Session{
				denySession(old, 3, false, tool("Read", 100), tool("WebFetch", 400)),
				denySession(in, 10, false, tool("Read", 100)),
			}, denyAll, 4000, 1000, 10, 1, "WebFetch"},
		{"median size over main and subagent sessions",
			[]fixedcontext.Session{
				denySession(old, 1, false, tool("WebFetch", 400)),
				denySession(old, 1, true, tool("WebFetch", 800), tool("NotebookEdit", 200)),
				denySession(in, 2, false, tool("Read", 100)),
			}, denyAll, 2 * (600 + 200), 400, 2, 1, "NotebookEdit,WebFetch"},
		{"no measured size: skipped, never invented",
			[]fixedcontext.Session{denySession(in, 5, false, tool("Read", 100))},
			denyAll, 0, 0, 0, 0, ""},
		{"tool still loaded: not counted",
			[]fixedcontext.Session{denySession(in, 5, false, tool("WebFetch", 400))},
			denyAll, 0, 0, 0, 0, ""},
		{"not in the deny list: not counted",
			[]fixedcontext.Session{
				denySession(old, 1, false, tool("WebFetch", 400)),
				denySession(in, 5, false, tool("Read", 100)),
			}, func(fixedcontext.Session) map[string]bool { return nil }, 0, 0, 0, 0, ""},
		{"before the window: sizes only",
			[]fixedcontext.Session{
				denySession(old, 1, false, tool("WebFetch", 400)),
				denySession(old, 9, false, tool("Read", 100)),
			}, denyAll, 0, 0, 0, 0, ""},
		{"subagent turns are not counted",
			[]fixedcontext.Session{
				denySession(old, 1, false, tool("WebFetch", 400)),
				denySession(in, 7, true, tool("Read", 100)),
			}, denyAll, 0, 0, 0, 0, ""},
		{"no logged tool list says nothing about absence",
			[]fixedcontext.Session{
				denySession(old, 1, false, tool("WebFetch", 400)),
				denySession(in, 7, false),
			}, denyAll, 0, 0, 0, 0, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := EstimateToolDeny(ToolDenyInput{Harness: "h", Sessions: c.sessions, Denied: c.denied, Since: since, Calibration: calib})
			if !got.Estimated || got.Harness != "h" {
				t.Fatalf("estimate not marked: %+v", got)
			}
			if got.Chars != c.wantChars || got.CacheReadTokens != c.wantTok || got.Turns != c.wantTurns || got.Sessions != c.wantSess {
				t.Fatalf("got chars %d tokens %d turns %d sessions %d, want %d %d %d %d",
					got.Chars, got.CacheReadTokens, got.Turns, got.Sessions, c.wantChars, c.wantTok, c.wantTurns, c.wantSess)
			}
			if s := strings.Join(got.Tools, ","); s != c.wantTools {
				t.Fatalf("tools %q, want %q", s, c.wantTools)
			}
		})
	}
}

// With no calibrated ratio the length is kept and no token figure is made.
func TestEstimateToolDenyUncalibrated(t *testing.T) {
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	got := EstimateToolDeny(ToolDenyInput{
		Sessions: []fixedcontext.Session{
			denySession(since.Add(-time.Hour), 1, false, tool("WebFetch", 400)),
			denySession(since.Add(time.Hour), 3, false, tool("Read", 100)),
		},
		Denied: func(fixedcontext.Session) map[string]bool { return map[string]bool{"WebFetch": true} },
		Since:  since,
	})
	if got.Chars != 1200 || got.CacheReadTokens != 0 {
		t.Fatalf("got chars %d tokens %d, want 1200 and 0", got.Chars, got.CacheReadTokens)
	}
}
