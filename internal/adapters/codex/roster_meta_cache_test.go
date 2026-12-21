// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A rollout first seen empty, then half-written, is read again once its
// session_meta line is complete: a failed decode is not cached for good.
func TestReadMeta_RetriesAfterFileGrows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rollout-a.jsonl")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := readMeta(path); ok {
		t.Fatal("empty rollout decoded")
	}
	line := record(t, "2026-12-15T14:00:00Z", "session_meta", map[string]any{
		"id": leadID, "session_id": rootID, "parent_thread_id": rootID, "thread_source": "subagent",
	})
	if err := os.WriteFile(path, []byte(line[:len(line)/2]), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := readMeta(path); ok {
		t.Fatal("half-written session_meta decoded")
	}
	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	m, ok := readMeta(path)
	if !ok || m.ID != leadID {
		t.Fatalf("grown rollout not re-read: %+v ok=%v", m, ok)
	}
}

func TestReadMeta_CacheStaysBounded(t *testing.T) {
	dir := t.TempDir()
	t.Cleanup(func() {
		metaMu.Lock()
		clear(metaCache)
		metaMu.Unlock()
	})
	for i := 0; i < maxCachedRollouts+10; i++ {
		p := filepath.Join(dir, fmt.Sprintf("rollout-%d.jsonl", i))
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		readMeta(p)
		if i%2 == 0 {
			os.Remove(p)
		}
	}
	metaMu.Lock()
	n := len(metaCache)
	metaMu.Unlock()
	if n > maxCachedRollouts {
		t.Fatalf("metaCache holds %d entries, cap %d", n, maxCachedRollouts)
	}
}

func TestReadMeta_EvictsHalfWithoutWipingExisting(t *testing.T) {
	dir := t.TempDir()
	metaMu.Lock()
	clear(metaCache)
	metaMu.Unlock()
	t.Cleanup(func() {
		metaMu.Lock()
		clear(metaCache)
		metaMu.Unlock()
	})
	for i := 0; i < maxCachedRollouts+10; i++ {
		p := filepath.Join(dir, fmt.Sprintf("rollout-%d.jsonl", i))
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		readMeta(p)
	}
	metaMu.Lock()
	n := len(metaCache)
	metaMu.Unlock()
	want := maxCachedRollouts/2 + 10
	if n != want {
		t.Fatalf("metaCache holds %d entries, want %d (half evicted, not wiped)", n, want)
	}
}
