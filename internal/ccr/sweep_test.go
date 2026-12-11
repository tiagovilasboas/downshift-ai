// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreSweepRemovesExpiredWithoutAWrite(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	s := Store{Dir: dir, TTL: 24 * time.Hour, MaxTotalBytes: 1 << 20, Now: func() time.Time { return now }}
	old := filepath.Join(dir, "old.txt")
	fresh := filepath.Join(dir, "fresh.txt")
	for _, p := range []string{old, fresh} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	past := now.Add(-25 * time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	s.Sweep()
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("expired entry kept: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatalf("fresh entry removed: %v", err)
	}
}

func TestStoreSweepTrimsToBudget(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	s := Store{Dir: dir, TTL: 24 * time.Hour, MaxTotalBytes: 10, Now: func() time.Time { return now }}
	for i, name := range []string{"a.txt", "b.txt"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, make([]byte, 8), 0o600); err != nil {
			t.Fatal(err)
		}
		at := now.Add(time.Duration(i-2) * time.Minute)
		_ = os.Chtimes(p, at, at)
	}
	s.Sweep()
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); !os.IsNotExist(err) {
		t.Fatal("oldest entry kept over budget")
	}
	if _, err := os.Stat(filepath.Join(dir, "b.txt")); err != nil {
		t.Fatal("newest entry removed")
	}
}

func TestStoreSweepMissingDirIsNoop(t *testing.T) {
	s := Store{Dir: filepath.Join(t.TempDir(), "absent"), TTL: time.Hour, Now: time.Now}
	s.Sweep()
}
