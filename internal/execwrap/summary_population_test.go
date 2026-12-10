// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// Rows that never ran a program (a refused command, a retrieve of stored
// output) are not runs: they stay out of Commands and RawBytes and are counted
// apart, so read-back bytes never enter the output denominator.
func TestSummarizeEventsKeepsNonRunsApart(t *testing.T) {
	ran := Event{Family: "go-test", RawBytes: 1000, EmittedBytes: 100, Compacted: true, ExitClass: ExitClassZero}
	refused := Event{Family: "other", ExitClass: ExitClassRefused, Passthrough: PassthroughRefused}
	retrieve := Event{Family: "other", RawBytes: 700, EmittedBytes: 700, ExitClass: ExitClassZero, Passthrough: PassthroughRetrieve}
	cases := []struct {
		name                                    string
		evs                                     []Event
		commands, raw, saved, refused, retrieve int64
	}{
		{"one run", []Event{ran}, 1, 1000, 900, 0, 0},
		{"refused is not a run", []Event{ran, refused}, 1, 1000, 900, 1, 0},
		{"retrieve is not a run", []Event{ran, retrieve}, 1, 1000, 900, 0, 1},
		{"both apart", []Event{refused, ran, retrieve, refused}, 1, 1000, 900, 2, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := SummarizeEvents(c.evs)
			if s.Commands != c.commands || s.RawBytes != c.raw || s.SavedBytes != c.saved ||
				s.Refused != c.refused || s.Retrieves != c.retrieve {
				t.Fatalf("commands %d raw %d saved %d refused %d retrieves %d, want %d %d %d %d %d",
					s.Commands, s.RawBytes, s.SavedBytes, s.Refused, s.Retrieves,
					c.commands, c.raw, c.saved, c.refused, c.retrieve)
			}
			if s.Failures != 0 || s.ByFamily["other"] != 0 {
				t.Fatalf("a non-run counted as a run: failures %d, other %d", s.Failures, s.ByFamily["other"])
			}
			var reasons int64
			for _, n := range s.PassthroughByReason {
				reasons += n
			}
			if reasons != s.Commands-s.Compacted {
				t.Fatalf("passthrough reasons %d, want Commands-Compacted %d", reasons, s.Commands-s.Compacted)
			}
		})
	}
}

// Every byte read back is netted against its own run's cut and never past it:
// a read-back larger than a run's cut takes that run to zero and the rest is
// RetrievedPastCutBytes, so SavedBytes is always the gross cut minus the
// read-back netted (RetrievedBytes - RetrievedPastCutBytes).
func TestSummarizeEventsNetsReadBackPerRun(t *testing.T) {
	cases := []struct {
		name      string
		retrieved map[string]int64
		saved     int64
		retrieve  int64
		pastCut   int64
	}{
		{"no read back", nil, 1800, 0, 0},
		{"part of one cut", map[string]int64{"aaaaaaaaaaaa": 300}, 1500, 300, 0},
		{"whole raw of one run: the other run's saving stays", map[string]int64{"aaaaaaaaaaaa": 1000}, 900, 1000, 100},
		{"more than both cuts", map[string]int64{"aaaaaaaaaaaa": 1000, "bbbbbbbbbbbb": 1500}, 0, 2500, 700},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			evs := []Event{
				{RawBytes: 1000, EmittedBytes: 100, Compacted: true, Kept: "aaaaaaaaaaaa"},
				{RawBytes: 1000, EmittedBytes: 100, Compacted: true, Kept: "bbbbbbbbbbbb"},
			}
			s := SummarizeEvents(ApplyRetrievals(evs, c.retrieved))
			if s.SavedBytes != c.saved || s.RetrievedBytes != c.retrieve || s.RetrievedPastCutBytes != c.pastCut {
				t.Fatalf("saved %d retrieved %d past cut %d, want %d %d %d", s.SavedBytes, s.RetrievedBytes, s.RetrievedPastCutBytes, c.saved, c.retrieve, c.pastCut)
			}
			var gross int64 = 1800
			if s.SavedBytes != gross-(s.RetrievedBytes-s.RetrievedPastCutBytes) {
				t.Fatalf("saved %d is not gross %d minus read back netted %d", s.SavedBytes, gross, s.RetrievedBytes-s.RetrievedPastCutBytes)
			}
		})
	}
}

func TestSummaryCountsUnverifiedNoKey(t *testing.T) {
	post := func(kept, tu string) Event {
		return Event{Entry: "post_tool_use", Compacted: true, Kept: kept, ToolUse: tu, Honor: HonorUnverified}
	}
	s := SummarizeEvents([]Event{post("", ""), post("", ""), post("", "h"), post("abc", "")})
	if s.Honor == nil || s.Honor.Unverified != 4 || s.Honor.UnverifiedNoKey != 2 {
		t.Fatalf("honor = %+v, want 4 unverified, 2 with no key", s.Honor)
	}
}
