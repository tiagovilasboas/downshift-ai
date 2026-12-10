// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// A read-back is netted against its own row's counted cut and never below
// zero for that row. Before, a row whose cut was zero after the baseline cap,
// or not honored, or unverified still had its read-back subtracted, so the
// total went below what was true.
func TestReadBackNettedOnlyAgainstCountedCut(t *testing.T) {
	ok := ExitClassZero
	cases := []struct {
		name                  string
		ev                    Event
		net, pastCap, pastCut int64
	}{
		// Emitted 5000 > baseline 2000: cut 0. Raw cut 95000, so 95000 of the
		// read-back is under the cap; the other 4000 used to be netted.
		{"zero cut after the baseline cap", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 5000, RetrievedBytes: 99000}, 0, 95000, 4000},
		{"not honored", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Honor: HonorNotFound, RetrievedBytes: 3000}, 0, 0, 3000},
		{"unverified", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Honor: HonorNoTranscript, RetrievedBytes: 3000}, 0, 0, 3000},
		{"honored, read back under the cut", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Honor: HonorHonored, RetrievedBytes: 3000}, 16500, 0, 0},
		{"honored, read back past the cut", Event{Entry: EntryHook, Harness: "z", ExitClass: ok, RawBytes: 1000, EmittedBytes: 100, RetrievedBytes: 1500}, 0, 0, 600},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ev := ApplyOutputCaps([]Event{c.ev}, testCaps)[0]
			if got := ev.NetSavedBytes(); got != c.net {
				t.Errorf("NetSavedBytes = %d, want %d", got, c.net)
			}
			if got := ev.UncappedNetSavedBytes(); got < 0 {
				t.Errorf("UncappedNetSavedBytes = %d, below zero", got)
			}
			if got := ev.RetrievedBytes - ev.chargedRetrievedBytes(); got != c.pastCap {
				t.Errorf("past cap = %d, want %d", got, c.pastCap)
			}
			if got := ev.RetrievedPastCutBytes(); got != c.pastCut {
				t.Errorf("RetrievedPastCutBytes = %d, want %d", got, c.pastCut)
			}
		})
	}
}

// Each byte read back lands in exactly one summary bucket (under the cap,
// past the counted cut, or netted), and the gross cut identity holds.
func TestReadBackCountedInOneSummaryOnly(t *testing.T) {
	ok := ExitClassZero
	evs := ApplyOutputCaps([]Event{
		{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 5000, RetrievedBytes: 99000, Compacted: true},
		{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Honor: HonorNotFound, RetrievedBytes: 3000, Compacted: true},
		{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, RetrievedBytes: 2000, Compacted: true},
	}, testCaps)
	s := SummarizeEvents(evs)
	if s.SavedBytes != 19500-2000 {
		t.Errorf("SavedBytes = %d, want %d: zeroed rows must not take back the third row's saving", s.SavedBytes, 19500-2000)
	}
	netted := s.RetrievedBytes - s.RetrievedPastCapBytes - s.RetrievedPastCutBytes
	if s.RetrievedPastCapBytes != 95000 || s.RetrievedPastCutBytes != 7000 || netted != 2000 {
		t.Errorf("past cap %d past cut %d netted %d, want 95000 7000 2000", s.RetrievedPastCapBytes, s.RetrievedPastCutBytes, netted)
	}
	if got := s.SavedBytes + netted + s.AddedBytes + s.NotHonoredBytes + s.UnverifiedBytes; got != s.GrossCutBytes {
		t.Errorf("gross cut identity: %d != %d", got, s.GrossCutBytes)
	}
}
