// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// A compact run charges the installed steering once per session, from the
// hook session hash or the harness's declared SessionEnv, and never on top
// of a row a hook already wrote.
func TestLogSteeringForExec(t *testing.T) {
	cc, _ := core.CapsFor("claude-code")
	if cc.SessionEnv == "" {
		t.Fatal("claude-code declares no SessionEnv")
	}
	hash := telemetry.HashSessionID("s1")
	cases := []struct {
		name     string
		harness  string
		sessions []string
		env      map[string]string
		preHook  bool
		want     int
	}{
		{"session hash, two runs", "codex", []string{hash, hash}, nil, false, 1},
		{"SessionEnv fallback", "claude-code", []string{"", ""}, map[string]string{cc.SessionEnv: "s1"}, false, 1},
		{"no session, no env: nothing", "codex", []string{"", ""}, nil, false, 0},
		{"codex session id", "codex", []string{"", ""}, map[string]string{"CODEX_SESSION_ID": "t1"}, false, 1},
		// A Codex child agent exports its own CODEX_THREAD_ID but the root's
		// CODEX_SESSION_ID, the id the hook payload carries: one charge.
		{"codex child after hook", "codex", []string{""}, map[string]string{"CODEX_SESSION_ID": "s1", "CODEX_THREAD_ID": "child"}, true, 1},
		{"other harness env ignored", "codex", []string{""}, map[string]string{cc.SessionEnv: "s1"}, false, 0},
		{"hook row already there", "claude-code", []string{hash}, nil, true, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			testenv.SetHome(t, home)
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
			size := installTestSteering(t, home, tc.harness)
			if tc.preHook {
				runSessionStart(strings.NewReader(sessionStartPayload("s1")), io.Discard, tc.harness)
			}
			for _, s := range tc.sessions {
				logSteeringForExec(tc.harness, s, func(k string) string { return tc.env[k] })
			}
			rows := fixedContextRows(t)
			if len(rows) != tc.want {
				t.Fatalf("rows = %d, want %d", len(rows), tc.want)
			}
			for _, r := range rows {
				if r.AddedBytes != int64(size) || r.Harness != tc.harness {
					t.Fatalf("row %+v, want %d bytes for %s", r, size, tc.harness)
				}
			}
		})
	}
}
