// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

const (
	claudeSpawnPayload = `{"hook_event_name":"PreToolUse","tool_name":"Agent","session_id":"s1","tool_use_id":"toolu_1","tool_input":{"prompt":"rename the userId variable","subagent_type":"general-purpose"}}`
	claudeShellPayload = `{"hook_event_name":"PreToolUse","tool_name":"Bash","session_id":"s1","tool_use_id":"toolu_2","tool_input":{"command":"git status --short"}}`
	codexSpawnPayload  = `{"hook_event_name":"PreToolUse","tool_name":"spawn_agent","session_id":"s1","tool_input":{"message":"rename the variable userId"}}`
)

// spawnRows are the added_fixed_context rows charged per spawn.
func spawnRows(t *testing.T) []execwrap.Event {
	t.Helper()
	var out []execwrap.Event
	for _, r := range fixedContextRows(t) {
		if r.Scope == execwrap.ScopeSpawn {
			out = append(out, r)
		}
	}
	return out
}

// A subagent spawn the shared runner lets through is charged the installed
// steering once, on a harness that declares SubagentLoadsSteering; a shell
// call, a harness without the capability and a missing steering block are not.
func TestSpawnChargesInstalledSteering(t *testing.T) {
	cases := []struct {
		name      string
		harness   string
		payload   string
		steering  bool
		decided   bool // the payload is a spawn the runner routes
		wantSpawn int
	}{
		{"claude-code spawn", "claude-code", claudeSpawnPayload, true, true, 1},
		{"claude-code shell call", "claude-code", claudeShellPayload, true, false, 0},
		{"codex spawn: capability unknown", "codex", codexSpawnPayload, true, true, 0},
		{"claude-code spawn, no steering installed", "claude-code", claudeSpawnPayload, false, true, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			testenv.SetHome(t, home)
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			eventLog := filepath.Join(t.TempDir(), "events.jsonl")
			t.Setenv("DOWNSHIFT_EVENT_LOG", eventLog)
			withExec(t, true, nil, true)
			size := 0
			if tc.steering {
				size = installTestSteering(t, home, tc.harness)
			}
			captureStderr(func() { captureStdout(func() { runHookFor(tc.harness, tc.payload) }) })
			if events, _ := telemetry.ReadEventsFrom(eventLog); tc.decided && len(events) == 0 {
				t.Fatal("the spawn recorded no decision: the case tests nothing")
			}
			rows := spawnRows(t)
			if len(rows) != tc.wantSpawn {
				t.Fatalf("spawn rows = %+v, want %d", rows, tc.wantSpawn)
			}
			for _, r := range rows {
				if r.Harness != tc.harness || r.Session != telemetry.HashSessionID("s1") || r.AddedBytes != int64(size) {
					t.Fatalf("row %+v, want harness %s, hashed s1, %d bytes", r, tc.harness, size)
				}
			}
		})
	}
}

// A failed append gives the session's claim back: no row and no marker, so a
// later event of the session logs the row.
func TestInstalledSteeringAppendFailureLeavesNoMarker(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)
	state := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", state)
	installTestSteering(t, home, "codex")
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	// A directory where the log file goes makes every append fail.
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	session := telemetry.HashSessionID("s1")
	logInstalledSteeringOnce("codex", session)
	if _, err := os.Stat(steeringMarker(filepath.Join(state, steeringSeenDir), "codex", session)); !os.IsNotExist(err) {
		t.Fatalf("marker left after a failed append: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	logInstalledSteeringOnce("codex", session)
	if rows := fixedContextRows(t); len(rows) != 1 {
		t.Fatalf("retry rows = %+v, want 1", rows)
	}
}

// Six hooks of one session racing still log one row.
func TestInstalledSteeringRaceLogsOneRow(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	installTestSteering(t, home, "codex")
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			logInstalledSteeringOnce("codex", telemetry.HashSessionID("s1"))
		}()
	}
	wg.Wait()
	if rows := fixedContextRows(t); len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
}
