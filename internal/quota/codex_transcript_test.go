// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFindLatestCodexTranscriptAcrossNestedDirs(t *testing.T) {
	codexHome := t.TempDir()
	root := filepath.Join(codexHome, "sessions")
	mustWrite := func(rel string, mod time.Time) string {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
		return p
	}

	base := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	mustWrite("2026/12/04/rollout-2026-12-04T09-00-00-old.jsonl", base.Add(-48*time.Hour))
	newest := mustWrite("2026/12/06/rollout-2026-12-06T09-30-00-new.jsonl", base.Add(-5*time.Minute))
	mustWrite("2026/12/05/rollout-2026-12-05T20-00-00-mid.jsonl", base.Add(-12*time.Hour))
	// Non-matching files with even newer timestamps must be ignored.
	mustWrite("2026/12/06/other.jsonl", base)
	mustWrite("2026/12/06/rollout-2026-12-06T10-00-00.json", base)

	got, err := FindLatestCodexTranscriptIn(root)
	if err != nil {
		t.Fatalf("FindLatestCodexTranscriptIn failed: %v", err)
	}
	if got != newest {
		t.Fatalf("got %q, want newest %q", got, newest)
	}

	// Env seam (CODEX_HOME) for FindLatestCodexTranscript().
	t.Setenv("CODEX_HOME", codexHome)
	gotEnv, err := FindLatestCodexTranscript()
	if err != nil {
		t.Fatalf("FindLatestCodexTranscript failed: %v", err)
	}
	if gotEnv != newest {
		t.Fatalf("env seam got %q, want %q", gotEnv, newest)
	}

	// Empty directory and missing directory must return an error.
	if _, err := FindLatestCodexTranscriptIn(t.TempDir()); err == nil {
		t.Fatal("expected error for empty sessions dir")
	}
	if _, err := FindLatestCodexTranscriptIn(filepath.Join(root, "does-not-exist")); err == nil {
		t.Fatal("expected error for missing sessions dir")
	}
}

func TestStoreBestEffortPersistsAndStaysFailOpen(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	path := filepath.Join(t.TempDir(), "quota.json")
	t.Setenv("DOWNSHIFT_QUOTA_FILE", path)

	s := fixture(now)
	StoreBestEffort(s)
	got, state := LoadDetailed("codex")
	if state != CachePresent || got == nil || !got.ObservedAt.Equal(s.ObservedAt) {
		t.Fatalf("expected persisted snapshot, got (%+v, %v)", got, state)
	}

	// Older observation must not overwrite newer cache.
	older := s
	older.ObservedAt = s.ObservedAt.Add(-time.Minute)
	older.ExpiresAt = older.ObservedAt.Add(2 * time.Minute)
	StoreBestEffort(older)
	got, _ = LoadDetailed("codex")
	if !got.ObservedAt.Equal(s.ObservedAt) {
		t.Fatalf("older snapshot overwrote newer: got %v, want %v", got.ObservedAt, s.ObservedAt)
	}

	// Empty-window snapshot must not overwrite a valid snapshot.
	empty := s
	empty.ObservedAt = now
	empty.ExpiresAt = now.Add(time.Minute)
	empty.Windows = nil
	StoreBestEffort(empty)
	got, _ = LoadDetailed("codex")
	if len(got.Windows) == 0 {
		t.Fatal("empty-window snapshot overwrote valid windows")
	}

	// Unwritable path must be ignored silently.
	blocker := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(blocker, "quota.json"))
	StoreBestEffort(s)
}
