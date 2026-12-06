// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/mainwork"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

func mainWorkRecords(t *testing.T, dir string) []mainwork.Record {
	t.Helper()
	recs, err := mainwork.Read(filepath.Join(dir, mainwork.FileName))
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

func TestPostToolUse_ReadIsRecordedAsMainWork(t *testing.T) {
	dir := isolateDownshiftState(t)
	payload, _ := json.Marshal(map[string]any{
		"session_id": "sess-read", "tool_name": "Read",
		"tool_input": map[string]any{"file_path": "/secret/path.go"}, "tool_response": map[string]any{"content": "x"},
	})
	claudecode.HandlePostToolUse(payload, "test", cat)
	recs := mainWorkRecords(t, dir)
	if len(recs) != 1 || recs[0].Tool != "Read" || recs[0].Category != "read" || recs[0].Harness != "claude-code" {
		t.Fatalf("records = %+v, want one Read/read record", recs)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, mainwork.FileName))
	if strings.Contains(string(raw), "secret") {
		t.Errorf("the log kept a path: %s", raw)
	}
}

func TestPostToolUse_SubagentReadIsNotMainWork(t *testing.T) {
	dir := isolateDownshiftState(t)
	payload, _ := json.Marshal(map[string]any{"session_id": "s", "agent_id": "agent-1", "tool_name": "Grep"})
	claudecode.HandlePostToolUse(payload, "test", cat)
	if recs := mainWorkRecords(t, dir); len(recs) != 0 {
		t.Fatalf("a subagent call was recorded: %+v", recs)
	}
}

// Read and search results reach only the work count, never the context sensor.
func TestPostToolUse_ReadDoesNotReachTheContextSensor(t *testing.T) {
	dir := isolateDownshiftState(t)
	writeContextConfig(t, dir, true)
	payload, _ := json.Marshal(map[string]any{
		"session_id": "sess-sensor-read", "tool_name": "Glob", "tool_response": map[string]any{"content": "a\nb\n"},
	})
	claudecode.HandlePostToolUse(payload, "test", cat)
	if _, err := os.Stat(filepath.Join(dir, "context-sensor.json")); err == nil {
		t.Error("the context sensor observed a Glob call")
	}
}

func TestPostToolUse_SubagentTranscriptPathIsNotMainWork(t *testing.T) {
	dir := isolateDownshiftState(t)
	payload, _ := json.Marshal(map[string]any{"session_id": "s", "tool_name": "Read", "transcript_path": "/h/.claude/projects/p/s/subagents/agent-1.jsonl"})
	claudecode.HandlePostToolUse(payload, "test", cat)
	if recs := mainWorkRecords(t, dir); len(recs) != 0 {
		t.Fatalf("a subagent transcript call was recorded: %+v", recs)
	}
}

func TestPostToolUse_FrontierMainWorkNudgesOnce(t *testing.T) {
	isolateDownshiftState(t)
	t.Setenv("DOWNSHIFT_MAINWORK_NUDGE_THRESHOLD", "3")
	t.Setenv("ANTHROPIC_MODEL", "opus")
	prev := telemetry.DirectionCatalog
	telemetry.DirectionCatalog = catalog.TierViewOf(cat)
	t.Cleanup(func() { telemetry.DirectionCatalog = prev })

	payload, _ := json.Marshal(map[string]any{
		"session_id": "sess-frontier-nudge",
		"tool_name":  "Read",
		"tool_input": map[string]any{"file_path": "a.go"},
	})
	for i := 1; i <= 2; i++ {
		out, _, _ := claudecode.HandlePostToolUse(payload, "test", cat)
		if out.HookSpecificOutput != nil {
			t.Fatalf("call %d returned unexpected HookSpecificOutput: %+v", i, out.HookSpecificOutput)
		}
	}
	out, _, _ := claudecode.HandlePostToolUse(payload, "test", cat)
	if out.HookSpecificOutput == nil || out.HookSpecificOutput.HookEventName != "PostToolUse" || !strings.Contains(out.HookSpecificOutput.AdditionalContext, "[tier=small]") {
		t.Fatalf("call 3 HookSpecificOutput = %+v, want PostToolUse AdditionalContext with [tier=small]", out.HookSpecificOutput)
	}
	out4, _, _ := claudecode.HandlePostToolUse(payload, "test", cat)
	if out4.HookSpecificOutput != nil {
		t.Fatalf("call 4 returned unexpected HookSpecificOutput: %+v", out4.HookSpecificOutput)
	}
}

func TestPostToolUse_NonFrontierMainWorkDoesNotNudge(t *testing.T) {
	isolateDownshiftState(t)
	t.Setenv("DOWNSHIFT_MAINWORK_NUDGE_THRESHOLD", "2")
	t.Setenv("ANTHROPIC_MODEL", "sonnet")
	prev := telemetry.DirectionCatalog
	telemetry.DirectionCatalog = catalog.TierViewOf(cat)
	t.Cleanup(func() { telemetry.DirectionCatalog = prev })

	payload, _ := json.Marshal(map[string]any{
		"session_id": "sess-mid-no-nudge",
		"tool_name":  "Read",
		"tool_input": map[string]any{"file_path": "a.go"},
	})
	for i := 1; i <= 3; i++ {
		out, _, _ := claudecode.HandlePostToolUse(payload, "test", cat)
		if out.HookSpecificOutput != nil {
			t.Fatalf("call %d returned unexpected HookSpecificOutput: %+v", i, out.HookSpecificOutput)
		}
	}
}
