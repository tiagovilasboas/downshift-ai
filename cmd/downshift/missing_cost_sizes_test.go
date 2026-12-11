// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// The per-session MCP size is charged only on a harness whose MCP rows carry
// a session (MCPSessionEnv); elsewhere no session could count as covered.
func TestMCPSessionBytes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), mcpStampDirName)
	now := time.Now()
	for _, h := range []string{"claude-code", "codex"} {
		if err := writeMCPStamp(dir, h, "abc", 897, now); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		harness string
		want    int
	}{
		{"claude-code", 897},
		{"codex", 0},
		{"no-such-harness", 0},
	}
	for _, c := range cases {
		if got := mcpSessionBytes(dir, c.harness); got != c.want {
			t.Errorf("%s: got %d, want %d", c.harness, got, c.want)
		}
	}
}

// Plan and delegate calls count as MCP evidence only while the exec log holds
// no added_mcp row; once one exists the telemetry log is not read.
func TestMCPCallsEvidence(t *testing.T) {
	now := time.Now()
	logPath := filepath.Join(t.TempDir(), "events.jsonl")
	t.Setenv("DOWNSHIFT_EVENT_LOG", logPath)
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	telemetry.Record(telemetry.MCPTool("plan", "", telemetry.ToolCounts{Steps: 2}))
	telemetry.Record(telemetry.MCPTool("delegate", "", telemetry.ToolCounts{Tasks: 1}))
	days := accounting.Scope{Kind: accounting.ScopeDays, Days: 7}
	addedMCP := execwrap.AddedEvent(execwrap.EntryAddedMCP, "claude-code", "s", 5, now)
	cases := []struct {
		name  string
		evs   []execwrap.Event
		scope accounting.Scope
		want  int
	}{
		{"no added_mcp row: calls counted", nil, days, 2},
		{"added_mcp row present: not read", []execwrap.Event{addedMCP}, days, 0},
		{"session scope: calls carry no session", nil, accounting.Scope{Kind: accounting.ScopeSession, SessionHash: "s"}, 0},
	}
	for _, c := range cases {
		if got := mcpCallsEvidence(c.evs, c.scope, now); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
