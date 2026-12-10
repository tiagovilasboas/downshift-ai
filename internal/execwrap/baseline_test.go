// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// testCaps gives harness "h" a shell limit (whole up to 30,000, else 2,000 on
// success; 10,000 either way on failure) and harness "z" none.
var testCaps = OutputCaps{"h": {DeliveryShell: {
	Success: OutputLimit{InlineBytes: 30000, OverflowBytes: 2000},
	Failure: OutputLimit{InlineBytes: 10000, OverflowBytes: 10000},
}}}

// oldNet is the formula before the harness limit: the raw cut minus every
// subtraction. The uncapped figure must equal it.
func oldNet(e Event) int64 {
	cut := max(0, e.RawBytes-e.EmittedBytes)
	kept := cut
	if e.Honor == HonorNotFound || e.Honor == HonorUnverified || e.Honor == HonorNoTranscript {
		kept = 0
	}
	return kept - e.RetrievedBytes - e.AddedBytes
}

func TestBaselineCutAndNet(t *testing.T) {
	ok, fail := ExitClassZero, ExitClassNonZero
	cases := []struct {
		name           string
		ev             Event
		base, cut, net int64
		overBaseline   bool
	}{
		{"hook above inline: preview is the baseline", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 2000, 1500, 1500, false},
		{"hook below inline: raw is the baseline", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 20000, EmittedBytes: 500}, 20000, 19500, 19500, false},
		{"emitted above the preview: cut is zero, the excess is subtracted", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 5000}, 2000, 0, -3000, true},
		{"failed run uses the failure limit", Event{Entry: EntryHook, Harness: "h", ExitClass: fail, RawBytes: 50000, EmittedBytes: 3000}, 10000, 7000, 7000, false},
		{"harness with no limit is unchanged", Event{Entry: EntryHook, Harness: "z", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 100000, 99500, 99500, false},
		{"direct run in a known harness is capped", Event{Entry: EntryDirect, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 2000, 1500, 1500, false},
		{"direct run with no harness named gets the strictest shell limit", Event{Entry: EntryDirect, Harness: HarnessUnknown, ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 2000, 1500, 1500, false},
		{"post-run shell row is capped", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 40000, EmittedBytes: 500}, 2000, 1500, 1500, false},
		{"post-run Read row is unchanged", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyReadTool, ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 100000, 99500, 99500, false},
		{"post-run MCP row is unchanged", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyMCPTool, ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 100000, 99500, 99500, false},
		{"legacy hook row (session, no entry) is capped", Event{Session: "s", Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 2000, 1500, 1500, false},
		{"legacy direct row (no session, no entry) is capped", Event{Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 2000, 1500, 1500, false},
		{"context compress is unchanged", Event{Entry: EntryContextCompress, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500}, 100000, 99500, 99500, false},
		{"added row is unchanged", Event{Entry: EntryAddedNudge, Harness: "h", Passthrough: PassthroughAdded, AddedBytes: 300}, 0, 0, -300, false},
		{"small read-back is absorbed by the hidden part", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500, RetrievedBytes: 500}, 2000, 1500, 1500, false},
		{"full read-back: net as negative as before, not more", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500, RetrievedBytes: 100000}, 2000, 1500, -500, false},
		{"not-found row with read-back", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 29000, EmittedBytes: 500, Honor: HonorNotFound, RetrievedBytes: 1000}, 29000, 28500, -1000, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ev := ApplyOutputCaps([]Event{c.ev}, testCaps)[0]
			if got := ev.BaselineBytes(); got != c.base && !ev.NotARun() {
				t.Errorf("BaselineBytes = %d, want %d", got, c.base)
			}
			if got := ev.CutBytes(); got != c.cut {
				t.Errorf("CutBytes = %d, want %d", got, c.cut)
			}
			if got := ev.NetSavedBytes(); got != c.net {
				t.Errorf("NetSavedBytes = %d, want %d", got, c.net)
			}
			if got, want := ev.UncappedNetSavedBytes(), oldNet(ev); got != want {
				t.Errorf("UncappedNetSavedBytes = %d, want the old formula %d", got, want)
			}
			if got := ev.OverBaselineBytes() > 0; got != c.overBaseline {
				t.Errorf("over baseline = %v, want %v", got, c.overBaseline)
			}
		})
	}
}

func TestSummarizeEventsBaselineTotals(t *testing.T) {
	evs := ApplyOutputCaps([]Event{
		{Entry: EntryHook, Harness: "h", ExitClass: ExitClassZero, RawBytes: 100000, EmittedBytes: 500, Compacted: true},
		{Entry: EntryHook, Harness: "h", ExitClass: ExitClassZero, RawBytes: 100000, EmittedBytes: 5000, Compacted: true},
		{Entry: EntryHook, Harness: "h", ExitClass: ExitClassZero, RawBytes: 20000, EmittedBytes: 500, Compacted: true},
		{Entry: EntryHook, Harness: "h", ExitClass: ExitClassZero, RawBytes: 100000, EmittedBytes: 500, Compacted: true, RetrievedBytes: 100000},
		{Entry: EntryAddedNudge, Harness: "h", Passthrough: PassthroughAdded, AddedBytes: 300},
	}, testCaps)
	s := SummarizeEvents(evs)
	var old int64
	for _, ev := range evs {
		old += oldNet(ev)
	}
	if s.UncappedSavedBytes != old {
		t.Errorf("UncappedSavedBytes = %d, want the old total %d", s.UncappedSavedBytes, old)
	}
	if want := int64(1500 - 3000 + 19500 - 500 - 300); s.SavedBytes != want {
		t.Errorf("SavedBytes = %d, want %d", s.SavedBytes, want)
	}
	if s.CappedRuns != 3 || s.OverBaselineRuns != 1 || s.OverBaselineBytes != 3000 {
		t.Errorf("capped %d over %d/%d, want 3, 1/3000", s.CappedRuns, s.OverBaselineRuns, s.OverBaselineBytes)
	}
	if s.BaselineBytes != 2000+2000+20000+2000 || s.RawCutBytes != 99500+95000+19500+99500 {
		t.Errorf("baseline %d raw cut %d", s.BaselineBytes, s.RawCutBytes)
	}
	// GrossCutBytes = Saved + (Retrieved - RetrievedPastCap) + Added + OverBaseline.
	if got := s.SavedBytes + s.RetrievedBytes - s.RetrievedPastCapBytes + s.AddedBytes + s.OverBaselineBytes; got != s.GrossCutBytes {
		t.Errorf("gross cut identity: %d != %d", got, s.GrossCutBytes)
	}
	if s.Limit != (OutputLimit{InlineBytes: 30000, OverflowBytes: 2000}) || s.LimitMixed {
		t.Errorf("Limit = %+v mixed %v", s.Limit, s.LimitMixed)
	}
}

// What Downshift prints through the harness's shell tool is cut by the same
// limit: an emitted output over the inline limit is seen as the overflow, so a
// large passthrough is neither a cut nor context over the default.
func TestSeenBytesUnderTheHarnessLimit(t *testing.T) {
	ok := ExitClassZero
	cases := []struct {
		name            string
		ev              Event
		seen, cut, over int64
	}{
		{"large passthrough of a direct run", Event{Entry: EntryDirect, Harness: "h", ExitClass: ok, RawBytes: 500000, EmittedBytes: 500000}, 2000, 0, 0},
		{"hook run emitting over the inline limit", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 500000, EmittedBytes: 40000}, 2000, 0, 0},
		{"hook run emitting under the inline limit", Event{Entry: EntryHook, Harness: "h", ExitClass: ok, RawBytes: 500000, EmittedBytes: 5000}, 5000, 0, 3000},
		{"post-run cut is seen whole", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 500000, EmittedBytes: 40000}, 40000, 0, 38000},
		{"not honored adds nothing", Event{Entry: EntryPostToolUse, Harness: "h", Family: FamilyGoTest, ExitClass: ok, RawBytes: 500000, EmittedBytes: 40000, Honor: HonorNotFound}, 40000, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ev := ApplyOutputCaps([]Event{c.ev}, testCaps)[0]
			if ev.SeenBytes() != c.seen || ev.CutBytes() != c.cut || ev.OverBaselineBytes() != c.over {
				t.Errorf("seen %d cut %d over %d, want %d, %d, %d", ev.SeenBytes(), ev.CutBytes(), ev.OverBaselineBytes(), c.seen, c.cut, c.over)
			}
		})
	}
}

// A direct run whose harness is not named gets the strictest shell limit any
// harness declares; a hook row with no harness stays unadjusted.
func TestStrictestShellForUnnamedDirectRuns(t *testing.T) {
	caps := OutputCaps{
		"wide":   {DeliveryShell: {Success: OutputLimit{InlineBytes: 50000, OverflowBytes: 50000}}},
		"narrow": {DeliveryShell: {Success: OutputLimit{InlineBytes: 30000, OverflowBytes: 2000}}},
		"read":   {DeliveryRead: {Success: OutputLimit{InlineBytes: 100, OverflowBytes: 10}}},
	}
	evs := ApplyOutputCaps([]Event{
		{Entry: EntryDirect, Harness: HarnessUnknown, ExitClass: ExitClassZero, RawBytes: 100000, EmittedBytes: 500},
		{Entry: EntryDirect, Harness: "", ExitClass: ExitClassZero, RawBytes: 100000, EmittedBytes: 500},
		{Entry: EntryHook, Session: "s", Harness: "", ExitClass: ExitClassZero, RawBytes: 100000, EmittedBytes: 500},
	}, caps)
	for i, want := range []int64{2000, 2000, 100000} {
		if got := evs[i].BaselineBytes(); got != want {
			t.Errorf("row %d baseline %d, want %d", i, got, want)
		}
	}
}
