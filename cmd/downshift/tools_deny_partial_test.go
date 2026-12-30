// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

// A read the time budget cut short must not become a deny list: with --yes
// and a spent budget the command says so and writes nothing.
func TestToolsDenyRefusesPartialRead(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	f := newDenyFixture(t, 12, true)
	var out, errw bytes.Buffer
	o := toolsDenyOptions{Scope: "local", Dir: f.proj, Home: f.home, In: strings.NewReader(""), Out: &out, Err: &errw,
		Now: func() time.Time { return time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC) }, Budget: -time.Second}
	if code, ok := parseToolsDeny(&o, []string{"--yes"}); !ok {
		t.Fatalf("parse failed: %d", code)
	}
	executeToolsDeny(o)
	if got := out.String() + errw.String(); !strings.Contains(got, "nothing is denied from a partial read") {
		t.Fatalf("no partial-read reason in output:\n%s", got)
	}
	if _, err := os.Stat(f.local()); err == nil {
		t.Fatal("settings file written from a partial read")
	}
}

// A truncated read in collectUnused (keep == nil) saves the sessions it already
// read to the per-log cache so a subsequent run finishes without re-reading
// them, and never denies tools while truncated.
func TestToolsDenyPartialReadCachesAndRefusesDeny(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	f := newDenyFixture(t, 10, false)
	caps, _ := core.CapsFor("claude-code")
	root := filepath.Join(f.home, filepath.FromSlash(caps.ContextLogDir))

	// The first unusedReaders logs are quick; the next ones, one per reader,
	// outlast the budget, so the last two are never started.
	const wantFirst = 2 * unusedReaders
	var firstReads, secondReads atomic.Int32
	ev1 := collectUnused("claude-code", root, caps.ToolDenyProtected, func(p string) (fixedcontext.Session, bool) {
		if firstReads.Add(1) > unusedReaders {
			time.Sleep(200 * time.Millisecond)
		}
		return claudecode.ReadFixedContext(p)
	}, nil, 150*time.Millisecond)
	if !ev1.truncated || ev1.read != wantFirst || firstReads.Load() != wantFirst {
		t.Fatalf("first read: truncated=%v read=%d firstReads=%d, want truncated=true read=%d", ev1.truncated, ev1.read, firstReads.Load(), wantFirst)
	}

	// Even with those sessions cached, a user-scope run that times out on the rest
	// must refuse to deny anything.
	var out, errw bytes.Buffer
	o := toolsDenyOptions{Scope: "user", Dir: f.proj, Home: f.home, In: strings.NewReader(""), Out: &out, Err: &errw,
		Now: func() time.Time { return time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC) }, Budget: -time.Second}
	if code, ok := parseToolsDeny(&o, []string{"--scope", "user", "--yes"}); !ok {
		t.Fatalf("parse failed: %d", code)
	}
	executeToolsDeny(o)
	if got := out.String() + errw.String(); !strings.Contains(got, "nothing is denied from a partial read") {
		t.Fatalf("no partial-read reason in user-scope output:\n%s", got)
	}
	userSettings := filepath.Join(f.home, ".claude", "settings.json")
	if _, err := os.Stat(userSettings); err == nil {
		t.Fatal("user settings file written from a truncated read")
	}

	// A subsequent run uses the cached entries and reads only the remaining two.
	ev2 := collectUnused("claude-code", root, caps.ToolDenyProtected, func(p string) (fixedcontext.Session, bool) {
		secondReads.Add(1)
		return claudecode.ReadFixedContext(p)
	}, nil, 10*time.Second)
	if ev2.truncated || ev2.sessions != 10 || secondReads.Load() != 10-wantFirst || len(ev2.cands) != 2 {
		t.Fatalf("second read: truncated=%v sessions=%d secondReads=%d cands=%v", ev2.truncated, ev2.sessions, secondReads.Load(), ev2.cands)
	}
}
