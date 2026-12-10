// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// A read-back is charged in full past the part the harness's cap hid anyway,
// even past the run's own cut and on a run whose cut counts zero: those bytes
// entered the context because of Downshift. RetrievedPastCutBytes says how much
// of it took the run below zero, and is never subtracted again.
func TestReadBackChargedPastTheCut(t *testing.T) {
	ok := ExitClassZero
	cases := []struct {
		name                  string
		ev                    Event
		net, pastCap, pastCut int64
	}{
		// Raw 10,000 shown inline, emitted 9,000, all 10,000 read back: paid
		// 19,000 where the harness alone shows 10,000.
		{"full read-back of an inline run", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 10000, EmittedBytes: 9000, RetrievedBytes: 10000}, -9000, 0, 9000},
		// Emitted 5000 > baseline 2000: cut 0 and 3000 over the default, also
		// subtracted; 95000 of the read-back is under the cap.
		{"zero cut after the baseline cap", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 5000, RetrievedBytes: 99000}, -7000, 95000, 4000},
		{"not honored", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Honor: HonorNotFound, RetrievedBytes: 3000}, -3000, 0, 3000},
		{"unverified", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Honor: HonorNoTranscript, RetrievedBytes: 3000}, -3000, 0, 3000},
		{"honored, read back under the cut", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Honor: HonorHonored, RetrievedBytes: 3000}, 16500, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ev := ApplyOutputCaps([]Event{c.ev}, testCaps)[0]
			if got := ev.NetSavedBytes(); got != c.net {
				t.Errorf("NetSavedBytes = %d, want %d", got, c.net)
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

// The past-cut figure is an "of which": the gross cut identity holds without
// it, and it never exceeds the charged read-back.
func TestReadBackPastCutIsOfWhich(t *testing.T) {
	ok := ExitClassZero
	evs := ApplyOutputCaps([]Event{
		{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 5000, RetrievedBytes: 99000, Compacted: true},
		{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Honor: HonorNotFound, RetrievedBytes: 3000, Compacted: true},
		{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, RetrievedBytes: 2000, Compacted: true},
	}, testCaps)
	s := SummarizeEvents(evs)
	if want := int64(-7000 - 3000 + 17500); s.SavedBytes != want {
		t.Errorf("SavedBytes = %d, want %d", s.SavedBytes, want)
	}
	charged := s.RetrievedBytes - s.RetrievedPastCapBytes
	if s.RetrievedPastCapBytes != 95000 || s.RetrievedPastCutBytes != 7000 || s.RetrievedPastCutBytes > charged {
		t.Errorf("past cap %d past cut %d charged %d", s.RetrievedPastCapBytes, s.RetrievedPastCutBytes, charged)
	}
	if got := s.SavedBytes + charged + s.AddedBytes + s.OverBaselineBytes + s.NotHonoredBytes + s.UnverifiedBytes; got != s.GrossCutBytes {
		t.Errorf("gross cut identity: %d != %d", got, s.GrossCutBytes)
	}
}

// A run whose raw output fits inline while its emitted output does not has a
// cut (the harness shows a preview of the emitted) and no raw cut. With no
// read-back, nothing is charged.
func TestNoReadBackChargeWithoutReadBack(t *testing.T) {
	ev := ApplyOutputCaps([]Event{{Entry: EntryHook, Harness: "h", ExitClass: ExitClassZero, RawBytes: 25000, EmittedBytes: 31000}}, testCaps)[0]
	if ev.chargedRetrievedBytes() != 0 || ev.NetSavedBytes() != 23000 {
		t.Errorf("charged %d net %d, want 0 and 23000", ev.chargedRetrievedBytes(), ev.NetSavedBytes())
	}
}

// Entry "unknown" marks a row written before the entry field, as an absent
// entry does: both are shell runs for the limit.
func TestUnknownEntryIsDeliveredByShell(t *testing.T) {
	for _, entry := range []string{"", "unknown"} {
		ev := ApplyOutputCaps([]Event{{Entry: entry, Harness: "h", ExitClass: ExitClassZero, RawBytes: 100000, EmittedBytes: 500}}, testCaps)[0]
		if ev.DeliveredBy() != DeliveryShell || ev.NetSavedBytes() != 1500 {
			t.Errorf("entry %q: delivered %q net %d, want shell and 1500", entry, ev.DeliveredBy(), ev.NetSavedBytes())
		}
	}
}
