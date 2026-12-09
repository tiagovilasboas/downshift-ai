// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCollect(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	mk := func(name string, age time.Duration) {
		p := filepath.Join(root, name)
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	mk("old.jsonl", 48*time.Hour)
	mk("a.jsonl", 3*time.Hour)
	mk("b.jsonl", 2*time.Hour)
	mk("c.jsonl", time.Hour)
	mk("note.txt", time.Hour)
	var order []string
	read := func(p string) (Session, bool) {
		order = append(order, filepath.Base(p))
		return Session{Turns: len(order)}, true
	}
	since := now.Add(-24 * time.Hour)
	got, n, trunc := Collect(root, since, 0, time.Time{}, read)
	if len(got) != 3 || n != 3 || trunc || order[0] != "c.jsonl" || order[2] != "a.jsonl" {
		t.Fatalf("newest first, old and non-jsonl skipped: got %d n=%d trunc=%v order=%v", len(got), n, trunc, order)
	}
	if got, _, _ := Collect(root, since, 2, time.Time{}, read); len(got) != 2 {
		t.Fatalf("limit 2 kept %d", len(got))
	}
	got, n, trunc = Collect(root, since, 0, now.Add(-time.Minute), read)
	if len(got) != 0 || n != 0 || !trunc {
		t.Fatalf("past deadline: got %d n=%d trunc=%v", len(got), n, trunc)
	}
	skip := func(string) (Session, bool) { return Session{}, false }
	if got, n, _ := Collect(root, since, 0, time.Time{}, skip); len(got) != 0 || n != 3 {
		t.Fatalf("skipped files: got %d n=%d", len(got), n)
	}
}
