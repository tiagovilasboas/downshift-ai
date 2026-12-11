// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// The stamp round-trips a sane size per harness and session, refuses names
// and sizes it cannot trust, and prunes stale stamps on the next write.
func TestMCPStampRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name             string
		harness, session string
		n, want          int
	}{
		{"claude-code session", "claude-code", "abc", 897, 897},
		{"unknown harness", "unknown", "abc", 897, 0},
		{"no session", "claude-code", "", 897, 0},
		{"separator in the name", "claude-code", "../x", 897, 0},
		{"zero size", "claude-code", "abc", 0, 0},
		{"implausible size", "claude-code", "abc", mcpStampMaxBytes + 1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), mcpStampDirName)
			if err := writeMCPStamp(dir, tc.harness, tc.session, tc.n, now); err != nil {
				t.Fatal(err)
			}
			if got := readMCPStamp(dir, tc.harness, tc.session); got != tc.want {
				t.Fatalf("read = %d, want %d", got, tc.want)
			}
		})
	}
	dir := filepath.Join(t.TempDir(), mcpStampDirName)
	_ = writeMCPStamp(dir, "claude-code", "old", 500, now)
	stale := now.Add(-mcpStampMaxAge - time.Hour)
	_ = os.Chtimes(filepath.Join(dir, "claude-code.old"), stale, stale)
	_ = writeMCPStamp(dir, "claude-code", "new", 700, now)
	_ = writeMCPStamp(dir, "codex", "x", 9000, now)
	if got := readMCPStamp(dir, "claude-code", "old"); got != 0 {
		t.Errorf("stale stamp kept: %d", got)
	}
	if got := maxMCPStamp(dir, "claude-code"); got != 700 {
		t.Errorf("max = %d, want 700 (other harnesses ignored)", got)
	}
}

// A claude-code spawn in a session whose MCP server stamped its instructions
// is charged them on the spawn row, beside the steering; no stamp charges no
// MCP bytes, and a harness without the capability is charged nothing.
func TestSpawnChargesMCPInstructions(t *testing.T) {
	cases := []struct {
		name     string
		harness  string
		payload  string
		steering bool
		stamp    int
		want     []int64 // spawn row bytes beyond the steering size
	}{
		{"stamp and steering", "claude-code", claudeSpawnPayload, true, 897, []int64{897}},
		{"stamp only", "claude-code", claudeSpawnPayload, false, 897, []int64{897}},
		{"no stamp", "claude-code", claudeSpawnPayload, true, 0, []int64{0}},
		{"codex: capability unknown", "codex", codexSpawnPayload, true, 897, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			testenv.SetHome(t, home)
			state := t.TempDir()
			t.Setenv("DOWNSHIFT_STATE_DIR", state)
			t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
			withExec(t, true, nil, true)
			size := 0
			if tc.steering {
				size = installTestSteering(t, home, tc.harness)
			}
			if tc.stamp > 0 {
				dir := filepath.Join(state, mcpStampDirName)
				if err := writeMCPStamp(dir, tc.harness, telemetry.HashSessionID("s1"), tc.stamp, time.Now()); err != nil {
					t.Fatal(err)
				}
			}
			captureStderr(func() { captureStdout(func() { runHookFor(tc.harness, tc.payload) }) })
			rows := spawnRows(t)
			if len(rows) != len(tc.want) {
				t.Fatalf("spawn rows = %+v, want %d", rows, len(tc.want))
			}
			for i, r := range rows {
				if r.AddedBytes != int64(size)+tc.want[i] {
					t.Fatalf("row bytes %d, want steering %d + MCP %d", r.AddedBytes, size, tc.want[i])
				}
			}
		})
	}
}

// End to end: a claude-code client that lists the tools leaves a stamp of the
// instructions the server sent, sized for the worker mode it resolved.
func TestMcpServerStampsInstructionsAtToolsList(t *testing.T) {
	root := mcpState(t)
	const sid = "2b3c4d5e-0000-4000-8000-123456789abc"
	t.Setenv("CLAUDE_CODE_SESSION_ID", sid)
	s := startMcp(t, root)
	for _, msg := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"claude-code","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	} {
		if _, err := io.WriteString(s.in, msg+"\n"); err != nil {
			t.Fatal(err)
		}
	}
	<-s.lines
	<-s.lines
	dir, err := paths.Join(mcpStampDirName)
	if err != nil {
		t.Fatal(err)
	}
	want := len(mcpInstructionsFor(resolveWorkerMode(resolvedDir(root), os.Getenv)))
	if got := readMCPStamp(dir, "claude-code", telemetry.HashSessionID(sid)); got != want || want == 0 {
		t.Fatalf("stamp = %d, want %d", got, want)
	}
}

// A spawn reading its session's stamp refreshes it, so a session that lives
// past mcpStampMaxAge keeps it; the report's maxMCPStamp refreshes nothing.
func TestMCPStampRefreshedBySpawnRead(t *testing.T) {
	old := time.Now().Add(-mcpStampMaxAge + time.Hour)
	cases := []struct {
		name      string
		read      func(dir string) int
		refreshed bool
	}{
		{"spawn read", func(dir string) int { return readMCPStamp(dir, "claude-code", "live") }, true},
		{"report max", func(dir string) int { return maxMCPStamp(dir, "claude-code") }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), mcpStampDirName)
			if err := writeMCPStamp(dir, "claude-code", "live", 897, old); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "claude-code.live")
			_ = os.Chtimes(path, old, old)
			if got := tc.read(dir); got != 897 {
				t.Fatalf("read = %d, want 897", got)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := info.ModTime().After(old.Add(time.Minute)); got != tc.refreshed {
				t.Fatalf("refreshed = %v, want %v", got, tc.refreshed)
			}
			// Two hours later a new session's write prunes only an unrefreshed stamp.
			_ = writeMCPStamp(dir, "claude-code", "other", 500, time.Now().Add(2*time.Hour))
			if kept := stampSize(path) > 0; kept != tc.refreshed {
				t.Fatalf("kept after prune = %v, want %v", kept, tc.refreshed)
			}
		})
	}
}
