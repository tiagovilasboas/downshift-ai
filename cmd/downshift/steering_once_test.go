// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// installTestSteering writes harness's steering file under home the way setup
// lays it out (the marked block in a managed file, the whole file otherwise)
// and returns the bytes InstalledSteeringBytes should count.
func installTestSteering(t *testing.T, home, harness string) int {
	t.Helper()
	for _, tg := range setup.Targets {
		if tg.Name != harness || tg.Steering == nil {
			continue
		}
		body := tg.Steering.Content
		if tg.Steering.Managed {
			begin, end := tg.Steering.Markers()
			body = begin + "\n" + body + "\n" + end
		}
		path := filepath.Join(home, filepath.FromSlash(tg.Steering.Path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		file := body
		if tg.Steering.Managed {
			file = "# mine\n" + body + "\n"
		}
		if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
			t.Fatal(err)
		}
		return len(body)
	}
	t.Fatalf("no steering target %q", harness)
	return 0
}

func fixedContextRows(t *testing.T) []execwrap.Event {
	t.Helper()
	var fixed []execwrap.Event
	for _, r := range sessionStartRows(t) {
		if r.Entry == execwrap.EntryAddedFixedContext {
			fixed = append(fixed, r)
		}
	}
	return fixed
}

func sessionStartPayload(id string) string {
	if id == "" {
		return `{"hook_event_name":"SessionStart","source":"resume"}`
	}
	return `{"hook_event_name":"SessionStart","session_id":"` + id + `","source":"resume"}`
}

// The steering row is logged once per (harness, session): SessionStart firing
// again (resume, clear, compact) and the shared runner's later events add
// nothing; a second session gets its own row; no session id logs nothing.
func TestInstalledSteeringLoggedOncePerSession(t *testing.T) {
	cases := []struct {
		name     string
		harness  string
		sessions []string // one SessionStart firing per entry, in order
		hookRuns int      // codex PreToolUse events through runHookAdapter (session "s1")
		want     map[string]int
	}{
		{"repeated SessionStart, one session", "claude-code", []string{"a", "a", "a", "a"}, 0, map[string]int{"a": 1}},
		{"two sessions", "claude-code", []string{"a", "b", "a", "b"}, 0, map[string]int{"a": 1, "b": 1}},
		{"no session id logs nothing", "claude-code", []string{"", ""}, 0, map[string]int{}},
		{"no SessionStart hook: first runner event", "codex", nil, 3, map[string]int{"s1": 1}},
		{"SessionStart then runner events, same session", "codex", []string{"s1", "s1"}, 2, map[string]int{"s1": 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			testenv.SetHome(t, home)
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
			size := installTestSteering(t, home, tc.harness)
			for _, id := range tc.sessions {
				if code := runSessionStart(strings.NewReader(sessionStartPayload(id)), io.Discard, tc.harness); code != 0 {
					t.Fatalf("exit = %d", code)
				}
			}
			if tc.hookRuns > 0 {
				withExec(t, true, nil, true)
				payload := codexBashPayload(t, "Bash", "git status --short")
				for i := 0; i < tc.hookRuns; i++ {
					captureStdout(func() { harnessRegistry["codex"].Hook(strings.NewReader(payload), cmdCat) })
				}
			}
			got := map[string]int{}
			for _, r := range fixedContextRows(t) {
				if r.Harness != tc.harness || r.AddedBytes != int64(size) {
					t.Fatalf("row %+v, want harness %s and %d bytes", r, tc.harness, size)
				}
				got[r.Session]++
			}
			if len(got) != len(tc.want) {
				t.Fatalf("rows per session = %v, want %v", got, tc.want)
			}
			for id, n := range tc.want {
				if got[telemetry.HashSessionID(id)] != n {
					t.Fatalf("rows per session = %v, want %v (hashed)", got, tc.want)
				}
			}
		})
	}
}

// A harness without steering installed writes no row and no marker, so later
// events stay a cheap miss rather than a pile of empty markers.
func TestInstalledSteeringAbsentWritesNothing(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	state := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", state)
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	logInstalledSteeringOnce("codex", telemetry.HashSessionID("s1"))
	if rows := fixedContextRows(t); len(rows) != 0 {
		t.Fatalf("rows = %+v", rows)
	}
	if _, err := os.Stat(filepath.Join(state, steeringSeenDir)); !os.IsNotExist(err) {
		t.Fatalf("marker dir exists: %v", err)
	}
}

// Markers past the TTL are pruned when a new session claims its own; fresh
// ones and the new marker stay.
func TestSteeringMarkersPrunedPastTTL(t *testing.T) {
	dir := t.TempDir()
	old, fresh := filepath.Join(dir, "old"), filepath.Join(dir, "fresh")
	for _, p := range []string{old, fresh} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-steeringSeenTTL - time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	if !claimSteeringMarker(dir, filepath.Join(dir, "new")) {
		t.Fatal("claim failed")
	}
	if claimSteeringMarker(dir, filepath.Join(dir, "new")) {
		t.Fatal("second claim of the same marker succeeded")
	}
	for p, want := range map[string]bool{old: false, fresh: true, filepath.Join(dir, "new"): true} {
		if _, err := os.Stat(p); (err == nil) != want {
			t.Errorf("%s exists = %v, want %v", filepath.Base(p), err == nil, want)
		}
	}
}
