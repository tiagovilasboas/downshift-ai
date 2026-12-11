// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

var burstCaps = OutputCaps{"claude-code": {DeliveryShell: {
	Success: OutputLimit{InlineBytes: 30000, OverflowBytes: 2000},
	Failure: OutputLimit{InlineBytes: 10000, OverflowBytes: 10000},
}}}

func directRun(ts string, raw, emitted int64) Event {
	return Event{TS: ts, Family: "go_test", Entry: EntryDirect, Harness: "claude-code", ExitClass: ExitClassZero, RawBytes: raw, EmittedBytes: emitted, Compacted: true}
}

// Direct runs logged in the same second by the same harness are one shell
// call: the harness caps their whole output once, so ten 25 KB runs that
// each fit the 30 KB limit alone are measured as one 250 KB output the
// harness would have shown as a 2 KB preview.
func TestBurstIsMeasuredAsOneShellCall(t *testing.T) {
	var evs []Event
	for range 10 {
		evs = append(evs, directRun("2026-12-01T10:00:00Z", 25000, 1000))
	}
	evs = append(evs, directRun("2026-12-01T10:00:05Z", 25000, 1000))
	ApplyOutputCaps(evs, burstCaps)
	var cut int64
	for _, ev := range evs[:10] {
		if ev.Burst == nil || ev.Burst.Runs != 10 {
			t.Fatalf("burst row without its share: %+v", ev.Burst)
		}
		cut += ev.CutBytes()
	}
	// Baseline 2,000 (preview of 250,000); seen 2,000 (preview of 10,000
	// emitted, which is under the 30,000 inline limit: seen whole, 10,000).
	// So the cut is max(0, 2,000 - 10,000) = 0 and 8,000 is over the default.
	if cut != 0 {
		t.Errorf("burst cut = %d, want 0", cut)
	}
	var over int64
	for _, ev := range evs[:10] {
		over += ev.OverBaselineBytes()
	}
	if over != 8000 {
		t.Errorf("burst over default = %d, want 8000", over)
	}
	if lone := evs[10]; lone.Burst != nil || lone.CutBytes() != 24000 {
		t.Errorf("a run alone keeps its own limit: burst %v cut %d", lone.Burst, lone.CutBytes())
	}
}

// Hook runs, post-run rows and runs of different harnesses are never
// grouped, and a burst that fits the inline limit keeps every byte.
func TestBurstOnlyGroupsDirectRunsOfOneHarness(t *testing.T) {
	hook := directRun("2026-12-01T10:00:00Z", 100, 10)
	hook.Entry, hook.Session = EntryHook, "s1"
	other := directRun("2026-12-01T10:00:00Z", 100, 10)
	other.Harness = "codex"
	small := []Event{directRun("2026-12-01T10:00:00Z", 100, 10), directRun("2026-12-01T10:00:00Z", 300, 30), hook, other}
	ApplyOutputCaps(small, burstCaps)
	if small[2].Burst != nil || small[3].Burst != nil {
		t.Fatal("hook and other-harness rows must stay alone")
	}
	if small[0].CutBytes() != 90 || small[1].CutBytes() != 270 {
		t.Errorf("a burst under the limit keeps raw minus emitted: %d %d", small[0].CutBytes(), small[1].CutBytes())
	}
}

// RetrievedPct divides by the gross cut the report's Net line uses (against
// the harness default baseline), not by the raw cut.
func TestRetrievedPctUsesBaselineCut(t *testing.T) {
	ev := directRun("2026-12-01T10:00:00Z", 50000, 1000)
	ev.RetrievedBytes = 500
	evs := []Event{ev}
	ApplyOutputCaps(evs, burstCaps)
	// Baseline preview 2,000, seen 1,000: gross cut 1,000 (raw cut 49,000).
	s := SummarizeEvents(evs)
	if s.GrossCutBytes != 1000 {
		t.Fatalf("gross cut = %d, want 1000", s.GrossCutBytes)
	}
	if s.RetrievedPct != 50 {
		t.Errorf("RetrievedPct = %.2f, want 50 (of the gross cut)", s.RetrievedPct)
	}
}
