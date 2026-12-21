// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"os"
	"path/filepath"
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
