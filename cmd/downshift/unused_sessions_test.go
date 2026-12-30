// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

// A large history of other directories must not eat the budget of a local run:
// their logs are told apart by their head and never read in full, and a second
// run reads nothing again.
func TestLocalScopeReadsOnlyItsOwnLogs(t *testing.T) {
	f := newDenyFixture(t, 12, true)
	root := filepath.Join(f.home, ".claude", "projects")
	other := `{"type":"user","cwd":"/elsewhere"}` + "\n"
	for i := range 200 {
		if err := os.WriteFile(filepath.Join(root, "p", fmt.Sprintf("other%d.jsonl", i)), []byte(other), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var reads atomic.Int32
	read := func(p string) (fixedcontext.Session, bool) {
		reads.Add(1)
		return claudecode.ReadFixedContext(p)
	}
	for run, want := range []int32{12, 0} {
		reads.Store(0)
		ev := collectUnused("claude-code", root, nil, read, inDir(f.proj, claudecode.ReadContextDir), 10*time.Second)
		if ev.truncated || ev.sessions != 12 || reads.Load() != want {
			t.Fatalf("run %d: truncated=%v sessions=%d reads=%d, want 12 sessions and %d reads", run, ev.truncated, ev.sessions, reads.Load(), want)
		}
	}
}

// One slow log must not keep the others from being read, and the sessions come
// back newest first whatever finished first.
func TestSlowLogDoesNotBlockTheOthers(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	root := t.TempDir()
	now := time.Now()
	for i := range 8 {
		p := filepath.Join(root, fmt.Sprintf("%d.jsonl", i))
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now, now.Add(-time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	var others atomic.Int32
	rest := make(chan struct{})
	read := func(p string) (fixedcontext.Session, bool) {
		name := filepath.Base(p)
		if name == "0.jsonl" {
			select {
			case <-rest:
			case <-time.After(5 * time.Second):
				t.Error("the other logs waited for the slow one")
			}
		} else if others.Add(1) == 7 {
			close(rest)
		}
		return fixedcontext.Session{Dir: name}, true
	}
	got, truncated := collectUnusedSessions("h", root, read, nil, now, now.Add(time.Minute))
	var order []string
	for _, s := range got {
		order = append(order, strings.TrimSuffix(s.Dir, ".jsonl"))
	}
	if truncated || strings.Join(order, "") != "01234567" {
		t.Fatalf("truncated=%v order=%v", truncated, order)
	}
}
