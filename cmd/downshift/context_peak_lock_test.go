// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// Parallel spawns of one message reach the same band at once: exactly one of
// them carries the note, and no other session's band is lost.
func TestContextPeakBand_ParallelSpawnsNoteOnce(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	if !contextPeakBandIsNew("claude-code/other", 1) {
		t.Fatal("first band of another session must be new")
	}
	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if contextPeakBandIsNew("claude-code/s1", 1) {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := wins.Load(); got != 1 {
		t.Fatalf("parallel spawns noted %d times, want 1", got)
	}
	if contextPeakBandIsNew("claude-code/other", 1) {
		t.Fatal("the other session's band was lost")
	}
}
