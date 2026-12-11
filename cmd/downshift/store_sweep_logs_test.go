// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// TestSweepIdleStoragePrunesRotatedLogsAndOrphans checks the sweep calls
// PruneAgedBackups (events, agents, main-work), PruneAgedGenerations (exec
// events, skips, retrievals) and cleanStateOrphans: aged generations and an
// orphan go, the live logs and fresh generations stay.
func TestSweepIdleStoragePrunesRotatedLogsAndOrphans(t *testing.T) {
	state := t.TempDir()
	t.Setenv(paths.EnvStateDir, state)
	t.Setenv("DOWNSHIFT_EVENT_LOG", "")
	old := 100 * sweepDay
	gone := []string{
		seedAged(t, state, "events.jsonl.2026-01-01T00-00-00", "{}\n", old),
		seedAged(t, state, "agents.jsonl.2026-01-01T00-00-00", "{}\n", old),
		seedAged(t, state, "main-work.jsonl.2026-01-01T00-00-00", "{}\n", old),
		seedAged(t, state, "exec-events.jsonl.1", "{}\n", old),
		seedAged(t, state, "exec-skips.jsonl.1", "{}\n", old),
		seedAged(t, state, "exec-retrievals.jsonl.1", "{}\n", old),
		seedAged(t, state, "mode.json", "{}", 0),
	}
	kept := []string{
		seedAged(t, state, "events.jsonl", "{}\n", old),
		seedAged(t, state, "events.jsonl.2026-12-01T00-00-00", "{}\n", 10*sweepDay),
		seedAged(t, state, "exec-events.jsonl", "{}\n", old),
		seedAged(t, state, "exec-events.jsonl.2", "{}\n", 10*sweepDay),
	}
	sweepIdleStorage(time.Now())
	for _, p := range gone {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("aged %s kept", p)
		}
	}
	for _, p := range kept {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s removed: %v", p, err)
		}
	}
}
