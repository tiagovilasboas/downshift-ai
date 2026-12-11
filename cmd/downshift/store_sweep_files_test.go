// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// TestStateFilePolicies runs each state-dir and temp policy of the sweep
// against a fixed clock: seed is written with mtime fakeNow-age.
func TestStateFilePolicies(t *testing.T) {
	cases := []struct {
		name  string
		rel   string // under the state dir, or under tmp when inTmp
		inTmp bool
		age   time.Duration
		gone  bool
	}{
		{"report-clear backup past 30 days by name", "backups/report-clear-20261101T000000Z/a", false, 0, true},
		{"report-clear backup within 30 days by name", "backups/report-clear-20261201T000000Z/a", false, 40 * sweepDay, false},
		{"report-clear backup with no stamp ages by mtime", "backups/report-clear-x/a", false, 0, false},
		{"other backup left to its owner", "backups/claude-settings-1/a", false, 60 * sweepDay, false},
		{"probe log idle 15 days", probeFileName, false, 15 * sweepDay, true},
		{"probe log written 13 days ago", probeFileName, false, 13 * sweepDay, false},
		{"spool leftover after 24 h", "downshift-spool-1", true, 25 * time.Hour, true},
		{"worker report in flight", "downshift-worker-1.txt", true, time.Hour, false},
		{"foreign temp file", "go-build-1", true, 60 * sweepDay, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state, tmp := t.TempDir(), t.TempDir()
			t.Setenv(paths.EnvStateDir, state)
			root := state
			if tc.inTmp {
				root = tmp
			}
			p := seedAged(t, root, tc.rel, "x", time.Since(fakeSweepNow.Add(-tc.age)))
			sweepReportClearBackups(fakeSweepNow)
			removeOlderThan(filepath.Join(state, probeFileName), probeMaxAge, fakeSweepNow)
			sweepTempLeaks(tmp, fakeSweepNow)
			if _, err := os.Stat(p); os.IsNotExist(err) != tc.gone {
				t.Fatalf("gone=%v, want %v", os.IsNotExist(err), tc.gone)
			}
		})
	}
}

var fakeSweepNow = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
