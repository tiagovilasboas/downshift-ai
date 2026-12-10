// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// A refusal note is netted in the day it was written, like the headline, and
// the refused row is not a command of that day.
func TestBuildPeriods_NetsRefusalNotes(t *testing.T) {
	run := execAt("2026-11-05T10:00:00Z", "claude-code", 1000, 200)
	refused := execwrap.Event{TS: "2026-11-05T11:00:00Z", Entry: "hook", Harness: "claude-code", Passthrough: execwrap.PassthroughRefused, AddedBytes: 400}
	rows := BuildPeriods(nil, []execwrap.Event{run, refused}, PeriodOptions{Per: PerDay, Now: time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)})
	if len(rows) != 1 || len(rows[0].Harnesses) != 1 {
		t.Fatalf("rows = %+v", rows)
	}
	h := rows[0].Harnesses[0]
	if h.Commands != 1 || h.CompactionTokens != (800-400)/4 {
		t.Fatalf("day %+v, want 1 command and (800-400)/4 tokens", h)
	}
	if want := Compute(nil, []execwrap.Event{run, refused}, Scope{Kind: ScopeAll}).Compactor.SavedBytes; want != 400 {
		t.Fatalf("headline saved %d, want 400", want)
	}
}
