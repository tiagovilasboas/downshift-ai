// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package workers

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStaleWorktrees(t *testing.T) {
	repo := makeRepo(t)
	add := func(id string) string {
		p := filepath.Join(repo, ".downshift", "worktrees", id)
		if _, err := gitOut(repo, "worktree", "add", "-q", "-b", "downshift/"+id, p, "HEAD"); err != nil {
			t.Fatal(err)
		}
		return p
	}
	age := func(p string, d time.Duration) {
		at := time.Now().Add(-d)
		if err := os.Chtimes(filepath.Join(p, ".git"), at, at); err != nil {
			t.Fatal(err)
		}
	}
	merged := add("w001") // nothing written, two hours old: merged into HEAD
	age(merged, 2*time.Hour)
	dirty := add("w002") // uncommitted work, two hours old: kept
	age(dirty, 2*time.Hour)
	if err := os.WriteFile(filepath.Join(dirty, "work.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	running := add("w003") // just started: kept
	old := add("w004")     // uncommitted work, but 15 days old: listed
	if err := os.WriteFile(filepath.Join(old, "work.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	age(old, 15*24*time.Hour)
	other := filepath.Join(t.TempDir(), "mine") // not a worker worktree
	if _, err := gitOut(repo, "worktree", "add", "-q", "-b", "downshift/other", other, "HEAD"); err != nil {
		t.Fatal(err)
	}
	age(other, 30*24*time.Hour)

	got := map[string]string{}
	for _, w := range StaleWorktrees(repo, time.Now()) {
		got[filepath.Base(w.Path)] = w.Reason
	}
	want := map[string]string{"w001": "merged", "w004": "older than 14 days"}
	if len(got) != len(want) || got["w001"] != want["w001"] || got["w004"] != want["w004"] {
		t.Fatalf("stale = %v, want %v (dirty %s, running %s)", got, want, dirty, running)
	}
	if StaleWorktrees(t.TempDir(), time.Now()) != nil {
		t.Fatal("outside a repository: want nothing")
	}
}
