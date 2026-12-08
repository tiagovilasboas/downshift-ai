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
