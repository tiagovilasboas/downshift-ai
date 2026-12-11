// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"reflect"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

func TestCompute_Ledger(t *testing.T) {
	recent := cheaperChild("s1", "new", time.Hour, 100, 1000)
	old := cheaperChild("s1", "old", 40*24*time.Hour, 500, 0)
	both := append(append([]telemetry.Event{}, recent...), old...)
	execs := []execwrap.Event{exec("s1", time.Hour, 400, 0, true), exec("s1", 40*24*time.Hour, 4000, 0, true)}
	none := tokencalib.Calibration{}
	note, ratio := none.Label(), none.View()
	cal := tokencalib.Calibration{BytesPerToken: 2, Steps: 40, Source: "claude-jsonl"}
	tests := []struct {
		name   string
		events []telemetry.Event
		execs  []execwrap.Event
		scope  Scope
		want   Ledger
	}{
		{name: "empty logs", scope: Scope{Kind: ScopeDays, Days: 7},
			want: Ledger{CompactorEstimate: note, TokenRatio: ratio}},
		{name: "routing only (per harness, not in the ledger)", events: recent, scope: Scope{Kind: ScopeDays, Days: 7},
			want: Ledger{CompactorEstimate: note, TokenRatio: ratio}},
		{name: "compactor only, saved bytes over four", execs: []execwrap.Event{exec("", time.Hour, 4100, 100, true)},
			scope: Scope{Kind: ScopeDays, Days: 7},
			want:  Ledger{CompactorSaved: 1000, CompactorEstimate: note, TokenRatio: ratio}},
		{name: "emitted above raw costs the excess", execs: []execwrap.Event{exec("", time.Hour, 100, 400, false)},
			scope: Scope{Kind: ScopeAll},
			want:  Ledger{CompactorSaved: -75, CompactorEstimate: note, TokenRatio: ratio}},
		{name: "window drops old routing and old compactor", events: both, execs: execs,
			scope: Scope{Kind: ScopeDays, Days: 30},
			want:  Ledger{CompactorSaved: 100, CompactorEstimate: note, TokenRatio: ratio}},
		{name: "all time keeps both", events: both, execs: execs, scope: Scope{Kind: ScopeAll},
			want: Ledger{CompactorSaved: 1100, CompactorEstimate: note, TokenRatio: ratio}},
		{name: "calibrated ratio and its label", execs: []execwrap.Event{exec("", time.Hour, 4100, 100, true)},
			scope: Scope{Kind: ScopeDays, Days: 7, Calibration: cal},
			want: Ledger{CompactorSaved: 2000, CompactorEstimate: "calibrated: 2.0 bytes/token on 40 of your steps",
				TokenRatio: tokencalib.View{BytesPerToken: 2, Calibrated: true, Steps: 40, Source: "claude-jsonl"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Compute(tc.events, tc.execs, tc.scope).Ledger
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ledger = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestLedgerLine(t *testing.T) {
	tests := []struct {
		name  string
		l     Ledger
		scope Scope
		want  string
	}{
		{name: "zero", l: Ledger{CompactorEstimate: tokencalib.Calibration{}.Label()}, scope: Scope{Kind: ScopeDays, Days: 7},
			want: "Token ledger (last 7 days): 0 cut by the compactor, all harnesses and direct runs (estimate: saved bytes / 4, not calibrated)"},
		{name: "calibrated", l: Ledger{CompactorSaved: 45_000, CompactorEstimate: tokencalib.Calibration{BytesPerToken: 2.2, Steps: 412}.Label()},
			scope: Scope{Kind: ScopeDays, Days: 7},
			want:  "Token ledger (last 7 days): 45k cut by the compactor, all harnesses and direct runs (calibrated: 2.2 bytes/token on 412 of your steps)"},
		{name: "compactor", l: Ledger{CompactorSaved: 45_000, CompactorEstimate: tokencalib.Calibration{}.Label()},
			scope: Scope{Kind: ScopeAll},
			want:  "Token ledger (retained log): 45k cut by the compactor, all harnesses and direct runs (estimate: saved bytes / 4, not calibrated)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := LedgerLine(tc.l, tc.scope); got != tc.want {
				t.Errorf("LedgerLine = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCompactorScopeLine(t *testing.T) {
	if got := CompactorScopeLine(Compactor{}, Scope{Kind: ScopeDays, Days: 7}); got != "" {
		t.Errorf("zero commands = %q, want empty", got)
	}
	got := CompactorScopeLine(Compactor{
		Commands: 2, Compacted: 1, RawBytes: 4400, SavedBytes: 4000, RetrievedBytes: 200,
	}, Scope{Kind: ScopeDays, Days: 30})
	want := "Compactor (last 30 days, all harnesses, direct runs included): 91% (3.9 KiB of 4.3 KiB) net cut, 2 runs, 1 compacted · 200 B read back (use `downshift report` for per-harness)"
	if got != want {
		t.Errorf("CompactorScopeLine =\n %q\nwant:\n %q", got, want)
	}
}
