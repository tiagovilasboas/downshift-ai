// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Every per-harness builder keeps direct runs in the direct bucket, so the
// harness figure is the same in the detail, the token rows, the periods and
// Compute's hook total.
func TestDirectRunsStayInTheirOwnBucket(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	hook := execwrap.Event{TS: ts, Entry: "hook", Session: "s", Harness: "claude-code", Family: "curl", RawBytes: 4000, EmittedBytes: 400, Compacted: true}
	tests := []struct {
		name       string
		direct     execwrap.Event
		wantHook   int64 // tokens
		wantDirect int64
	}{
		{"entry direct tagged with the harness", execwrap.Event{TS: ts, Entry: "direct", Harness: "claude-code", Family: "curl", RawBytes: 8000, EmittedBytes: 800, Compacted: true}, 900, 1800},
		{"legacy row, no entry, no session", execwrap.Event{TS: ts, Harness: "claude-code", Family: "curl", RawBytes: 8000, EmittedBytes: 800, Compacted: true}, 900, 1800},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evs := []execwrap.Event{hook, tt.direct}
			scope := Scope{Kind: ScopeAll}
			compute := byHarnessAt(nil, evs, nil, scope, now)

			detail := map[string]int64{}
			for _, h := range BuildCompactionDetail(evs, nil, scope, now).Harnesses {
				for _, f := range h.Families {
					detail[h.Harness] += f.AvoidedTokens
				}
			}
			tokens := map[string]int64{}
			for _, r := range TokensByHarness(nil, evs, scope, nil) {
				tokens[r.Harness] = r.CompactorAvoided
			}
			periods := map[string]int64{}
			for _, row := range BuildPeriods(nil, evs, PeriodOptions{Per: PerDay, Now: now, Loc: time.UTC}) {
				for _, h := range row.Harnesses {
					periods[h.Harness] += h.CompactionTokens
				}
			}
			for name, got := range map[string]map[string]int64{"detail": detail, "tokens": tokens, "periods": periods} {
				if got["claude-code"] != tt.wantHook || got[DirectHarness] != tt.wantDirect {
					t.Errorf("%s: claude-code=%d direct=%d, want %d / %d", name, got["claude-code"], got[DirectHarness], tt.wantHook, tt.wantDirect)
				}
				if c := compute["claude-code"].Compactor.Tokens; c != got["claude-code"] {
					t.Errorf("%s claude-code %d != Compute %d", name, got["claude-code"], c)
				}
				if c := compute[DirectHarness].Direct.Tokens; c != got[DirectHarness] {
					t.Errorf("%s direct %d != Compute %d", name, got[DirectHarness], c)
				}
			}
		})
	}
}
