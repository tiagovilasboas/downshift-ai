// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func oldLock(t *testing.T, path string, at time.Time) {
	t.Helper()
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

// A hook that died left the lock behind and many spawns find it at once: only
// one may hold it at a time.
func TestContextPeakStaleLockHasOneHolder(t *testing.T) {
	dir := t.TempDir()
	for round := 0; round < 300; round++ {
		state := filepath.Join(dir, "state.json")
		oldLock(t, state+".lock", time.Now().Add(-time.Minute))
		var holders, taken atomic.Int32
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				unlock, ok := lockContextPeakState(state)
				if !ok {
					return
				}
				taken.Add(1)
				if n := holders.Add(1); n != 1 {
					t.Errorf("round %d: %d holders at once", round, n)
				}
				time.Sleep(200 * time.Microsecond)
				holders.Add(-1)
				unlock()
			}()
		}
		close(start)
		wg.Wait()
		if taken.Load() == 0 {
			t.Fatalf("round %d: nobody recovered the stale lock", round)
		}
		if t.Failed() {
			return
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatalf("lock files left behind: %v", left)
	}
}

func TestContextPeakLockFromTheFutureIsStale(t *testing.T) {
	state := filepath.Join(t.TempDir(), "state.json")
	oldLock(t, state+".lock", time.Now().Add(time.Hour))
	unlock, ok := lockContextPeakState(state)
	if !ok {
		t.Fatal("a lock dated in the future blocks forever")
	}
	unlock()
	oldLock(t, state+".lock", time.Now())
	if _, ok := lockContextPeakState(state); ok {
		t.Fatal("took a live holder's lock")
	}
}

// A state directory nobody can write to must not cost the full wait.
func TestContextPeakLockGivesUpWhereItCannotWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	for name, prepare := range map[string]func(){
		"missing directory": func() {},
		"read-only directory": func() {
			if err := os.Mkdir(dir, 0o500); err != nil {
				t.Fatal(err)
			}
		},
	} {
		prepare()
		start := time.Now()
		if unlock, ok := lockContextPeakState(filepath.Join(dir, "state.json")); ok {
			unlock()
			t.Skip("the directory is writable for this user")
		}
		if d := time.Since(start); d > 100*time.Millisecond {
			t.Fatalf("%s: gave up after %v, want a few ms", name, d)
		}
		_ = os.Remove(dir)
	}
}
