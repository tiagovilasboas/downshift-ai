// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Direct runs get their own detail group, like the per-harness row (splitDirect),
// so a harness's family tokens equal its row's gross figure and never include a
// hand-run `downshift compact` booked under the same harness tag.
func TestBuildCompactionDetail_DirectRunsApart(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	tests := []struct {
		name       string
		evs        []execwrap.Event
		wantHarn   int64 // commands in claude-code
		wantDirect int64
	}{
		{"hook only", []execwrap.Event{
			{TS: ts, Entry: "hook", Session: "s", Harness: "claude-code", Family: "curl", RawBytes: 4000, EmittedBytes: 400, Compacted: true},
		}, 1, 0},
		{"direct tagged with the harness", []execwrap.Event{
			{TS: ts, Entry: "hook", Session: "s", Harness: "claude-code", Family: "curl", RawBytes: 4000, EmittedBytes: 400, Compacted: true},
			{TS: ts, Entry: "direct", Harness: "claude-code", Family: "curl", RawBytes: 8000, EmittedBytes: 800, Compacted: true},
		}, 1, 1},
		{"legacy row without entry or session", []execwrap.Event{
			{TS: ts, Harness: "claude-code", Family: "wget", RawBytes: 4000, EmittedBytes: 400, Compacted: true},
		}, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scope := Scope{Kind: ScopeAll}
			d := BuildCompactionDetail(tt.evs, nil, scope, now)
			byName := map[string]HarnessCompaction{}
			for _, h := range d.Harnesses {
				byName[h.Harness] = h
			}
			if got := byName["claude-code"].Commands; got != tt.wantHarn {
				t.Errorf("claude-code commands = %d, want %d", got, tt.wantHarn)
			}
			if got := byName[DirectHarness].Commands; got != tt.wantDirect {
				t.Errorf("direct commands = %d, want %d", got, tt.wantDirect)
			}
			// The family tokens of claude-code reconcile with the per-harness
			// row: the hook runs' saved bytes (no read-back here), gross.
			row := byHarnessAt(nil, tt.evs, nil, scope, now)["claude-code"]
			var fam, famCmds int64
			for _, f := range byName["claude-code"].Families {
				fam += f.AvoidedTokens
				famCmds += f.Commands
			}
			if fam != row.Compactor.Tokens || famCmds != row.Compactor.Commands {
				t.Errorf("families = %d tokens / %d runs, row = %d / %d", fam, famCmds,
					row.Compactor.Tokens, row.Compactor.Commands)
			}
		})
	}
}
