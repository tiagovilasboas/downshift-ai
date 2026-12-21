// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func lockTestSnapshot() Snapshot {
	now := time.Now().UTC().Add(-time.Second)
	used := 10.0
	return Snapshot{Version: 1, Harness: "codex", Source: "codex-usage", ObservedAt: now, ExpiresAt: now.Add(5 * time.Minute),
		Windows: []Window{{ID: "w", Scope: "harness", UsedPercent: &used, ResetsAt: now.Add(time.Hour)}}}
}

// TestStoreRecoversStaleLock: a writer killed inside Store left quota.json.lock
// behind. Before the fix every later Store failed with "quota cache busy".
func TestStoreRecoversStaleLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "quota.json")
	lock := path + ".lock"
	if err := os.Mkdir(lock, 0o700); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * staleQuotaLock)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	if err := Store(path, lockTestSnapshot()); err != nil {
		t.Fatalf("Store with an abandoned lock = %v, want recovery", err)
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Fatalf("lock left behind after Store: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("quota.json not written: %v", err)
	}
}

// TestStoreKeepsLiveLock: a fresh lock belongs to a live writer and is honoured.
func TestStoreKeepsLiveLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "quota.json")
	if err := os.Mkdir(path+".lock", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Store(path, lockTestSnapshot()); err == nil {
		t.Fatal("Store took a live writer's lock")
	}
	if _, err := os.Stat(path + ".lock"); err != nil {
		t.Fatalf("live lock removed: %v", err)
	}
}

func TestStoreConcurrentStaleLockRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "quota.json")
	lock := path + ".lock"
	if err := os.Mkdir(lock, 0o700); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * staleQuotaLock)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			snap := lockTestSnapshot()
			snap.Harness = fmt.Sprintf("harness-%02d", idx)
			if err := Store(path, snap); err != nil {
				errs <- fmt.Errorf("worker %d: %w", idx, err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Harnesses) != workers {
		t.Fatalf("persisted %d harnesses, want %d", len(f.Harnesses), workers)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".lock") {
			t.Fatalf("leftover lock entry %q", e.Name())
		}
	}
}

func TestStoreRecoversExpiredReclaimLockSafely(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "quota.json")
	lock := path + ".lock"
	reclaim := lock + ".reclaim"
	for _, p := range []string{lock, reclaim} {
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-2 * staleQuotaLock)
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}

	const workers = 12
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			snap := lockTestSnapshot()
			snap.Harness = fmt.Sprintf("reclaim-%02d", idx)
			if err := Store(path, snap); err != nil {
				errs <- fmt.Errorf("worker %d: %w", idx, err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".lock") {
			t.Fatalf("leftover lock entry %q", e.Name())
		}
	}
}
