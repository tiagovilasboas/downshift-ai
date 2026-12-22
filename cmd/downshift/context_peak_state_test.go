// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
)

// A band that cannot be written gives no note, else the note would repeat. The
// test holds the lock so the state file turns into a directory between the
// function's first check and its write.
func TestContextPeakFailedStateWriteGivesNoNote(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", dir)
	state := filepath.Join(dir, contextPeakStateFile)
	oldLock(t, state+".lock", time.Now())
	// A stale reclaim guard: it disappears once the function waits on the lock.
	guard := state + ".lock.reclaim"
	if err := os.Mkdir(guard, 0o700); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(guard, old, old); err != nil {
		t.Fatal(err)
	}
	done := make(chan bool, 1)
	go func() { done <- contextPeakBandIsNew("h/s", 1) }()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		if _, err := os.Stat(guard); os.IsNotExist(err) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the function never reached the lock")
		}
	}
	if err := os.Mkdir(state, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(state + ".lock"); err != nil {
		t.Fatal(err)
	}
	if <-done {
		t.Fatal("a band that was not recorded must give no note")
	}
}

type sizedEvent struct{ tokens int64 }

func (e sizedEvent) ContextTokens() (int64, bool) { return e.tokens, true }

type notedAnswer struct{ note string }

func (notedAnswer) WithNote(note string) any { return notedAnswer{note} }

// The answer has a note form, but the harness does not declare that it can
// return one: the answer stays as it is and the crossing is marked unseen.
func TestContextPeakNoteNeedsCanReturnNote(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv(contextpeak.NudgeEnv, "1")
	t.Setenv(contextpeak.ThresholdEnv, "1000")
	answer, unseen := withContextPeakNote("codex", "s", sizedEvent{1500}, notedAnswer{})
	if answer != (notedAnswer{}) || !unseen {
		t.Fatalf("answer = %+v, unseen = %v; want it unchanged and unseen", answer, unseen)
	}
}

// Past the session cap the oldest entries go, never the one just written.
func TestPruneContextPeakStateDropsTheOldest(t *testing.T) {
	state := map[string]contextPeakEntry{}
	for i := 0; i < contextPeakMaxSessions+2; i++ {
		state[fmt.Sprint(i)] = contextPeakEntry{Band: 1, UpdatedAt: int64(i)}
	}
	pruneContextPeakState(state, "0") // the oldest of all is the one being written
	if len(state) != contextPeakMaxSessions {
		t.Fatalf("len = %d, want %d", len(state), contextPeakMaxSessions)
	}
	for key, want := range map[string]bool{"0": true, "1": false, "2": false, "3": true, fmt.Sprint(contextPeakMaxSessions + 1): true} {
		if _, ok := state[key]; ok != want {
			t.Errorf("session %s kept = %v, want %v", key, ok, want)
		}
	}
}
