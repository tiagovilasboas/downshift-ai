// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// The report reads wider than a hook: no size or file cap, the window's files
// only, a long deadline; hooks and doctor keep the adapter's defaults.
func TestReportReadOptionsAreWiderThanTheHookDefaults(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	o := ReportReadOptions(30, now)
	if o.MaxFileBytes < 1<<40 || o.MaxTotalBytes < 1<<40 || o.MaxFiles < 1<<20 || o.Timeout != 30*time.Second {
		t.Errorf("limits not widened: %+v", o)
	}
	if want := now.Add(-30 * 24 * time.Hour); !o.ModifiedSince.Equal(want) {
		t.Errorf("modified since = %v, want %v", o.ModifiedSince, want)
	}
	if !ReportReadOptions(0, now).ModifiedSince.IsZero() {
		t.Error("all-time report must not filter by modification time")
	}
}

// The honor rows carry the harness-capped size, so a capped post-run row's
// uncut result (about the cap, far below raw) cannot pass as a decorated cut.
func TestHonorRowsCarryTheCappedSize(t *testing.T) {
	ev := execwrap.Event{Entry: Entry, Compacted: true, Family: execwrap.FamilyGoTest, Kept: "0123456789ab",
		RawBytes: 60000, EmittedBytes: 29500, Limit: execwrap.OutputLimit{InlineBytes: 30000}}
	rows := HonorRowsOf([]execwrap.Event{ev})
	if rows[0].BaselineBytes != 30000 || rows[0].RawBytes != 60000 {
		t.Fatalf("row = %+v, want baseline 30000 and raw 60000", rows[0])
	}
}
