// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

func writeRosterTranscript(t *testing.T, brain, convID string, mod time.Time, lines ...string) string {
	t.Helper()
	dir := filepath.Join(brain, convID, ".system_generated", "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "transcript.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !mod.IsZero() {
		if err := os.Chtimes(path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func plannerLine(ts, model string, inputTokens, cacheRead int64) string {
	raw, _ := json.Marshal(map[string]any{
		"type":              "PLANNER_RESPONSE",
		"created_at":        ts,
		"model":             model,
		"input_tokens":      inputTokens,
		"cache_read_tokens": cacheRead,
	})
	return string(raw)
}

func subagentLine(ts, childID string) string {
	content := "Created At: " + ts + "\nCreated the following subagent:\n{\n  \"conversationId\": \"" + childID + "\",\n  \"logAbsoluteUri\": \"file:///tmp/" + childID + "\"\n}\nThe subagent will send you a message."
	raw, _ := json.Marshal(map[string]any{
		"type":       "GENERIC",
		"created_at": ts,
		"content":    content,
	})
	return string(raw)
}

func TestLatestConversationPicksNewestParentAndSkipsChildren(t *testing.T) {
	brain := t.TempDir()
	t.Setenv("DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR", brain)
	now := time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)

	// Stale parent outside 3-day window.
	writeRosterTranscript(t, brain, "parent-stale", now.Add(-4*24*time.Hour),
		plannerLine("2026-12-17T10:00:00Z", "model-old", 100, 0))
	// Older parent within window.
	writeRosterTranscript(t, brain, "parent-old", now.Add(-2*time.Hour),
		plannerLine("2026-12-21T18:00:00Z", "model-a", 100, 0))
	// Newest parent within window that spawned child-newest.
	writeRosterTranscript(t, brain, "parent-new", now.Add(-5*time.Minute),
		plannerLine("2026-12-21T19:50:00Z", "model-b", 200, 0),
		subagentLine("2026-12-21T19:51:00Z", "child-newest"))
	// Child subagent has the most recent mtime, must be skipped.
	writeRosterTranscript(t, brain, "child-newest", now.Add(-1*time.Minute),
		plannerLine("2026-12-21T19:59:00Z", "model-c", 300, 0))

	if got := LatestConversation(now); got != "parent-new" {
		t.Fatalf("LatestConversation = %q, want %q", got, "parent-new")
	}
}

func TestReadRosterLinksChildrenAndComputesMetrics(t *testing.T) {
	brain := t.TempDir()
	t.Setenv("DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR", brain)
	now := time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)

	writeRosterTranscript(t, brain, "root-1", now.Add(-2*time.Minute),
		plannerLine("2026-12-21T19:50:00Z", "model-root-v1", 1000, 500),
		subagentLine("2026-12-21T19:51:00Z", "child-running"),
		subagentLine("2026-12-21T19:51:05Z", "child-running"), // duplicate spawn notice
		subagentLine("2026-12-21T19:52:00Z", "child-done"),
		subagentLine("2026-12-21T19:52:30Z", "child-future"),
		plannerLine("2026-12-21T19:58:00Z", "model-root-v2", 2000, 1000),
	)

	// Running child: touched 30s ago (< 90s).
	writeRosterTranscript(t, brain, "child-running", now.Add(-30*time.Second),
		plannerLine("2026-12-21T19:51:10Z", "model-child-1", 4000, 1000),
		plannerLine("2026-12-21T19:59:30Z", "model-child-2", 2000, 500),
	)

	// Completed child: touched 5m ago (>= 90s), peak = 3000 + 7000 = 10000.
	writeRosterTranscript(t, brain, "child-done", now.Add(-5*time.Minute),
		plannerLine("2026-12-21T19:52:10Z", "model-done", 1000, 2000),
		plannerLine("2026-12-21T19:55:00Z", "model-done", 3000, 7000),
	)

	// Child with future timestamp: Ended must be clamped <= now.
	writeRosterTranscript(t, brain, "child-future", now.Add(5*time.Minute),
		plannerLine("2026-12-21T20:05:00Z", "model-future", 500, 0),
	)

	roster, ok := ReadRoster("root-1", now)
	if !ok {
		t.Fatal("ReadRoster returned ok=false")
	}
	if roster.Conversation != "root-1" || roster.RootModel != "model-root-v2" {
		t.Fatalf("root mismatch: %+v", roster)
	}
	if len(roster.Agents) != 3 {
		t.Fatalf("got %d agents, want 3: %+v", len(roster.Agents), roster.Agents)
	}

	running := roster.Agents[0]
	if running.ID != "child-running" || running.Parent != "root-1" || running.Depth != 1 {
		t.Errorf("running identity = %+v", running)
	}
	if running.Model != "model-child-2" || running.PeakContext != 5000 {
		t.Errorf("running model/peak = %q / %d", running.Model, running.PeakContext)
	}
	if running.Status != agentpanel.Running || !running.Ended.IsZero() {
		t.Errorf("running status/ended = %q / %v", running.Status, running.Ended)
	}
	wantStart := time.Date(2026, 12, 21, 19, 51, 10, 0, time.UTC)
	wantTouched := time.Date(2026, 12, 21, 19, 59, 30, 0, time.UTC)
	if !running.Started.Equal(wantStart) || !running.Touched.Equal(wantTouched) {
		t.Errorf("running times = %v / %v, want %v / %v", running.Started, running.Touched, wantStart, wantTouched)
	}

	done := roster.Agents[1]
	if done.ID != "child-done" || done.Status != agentpanel.Completed || done.PeakContext != 10000 {
		t.Errorf("done = %+v", done)
	}
	wantDoneEnd := time.Date(2026, 12, 21, 19, 55, 0, 0, time.UTC)
	if !done.Ended.Equal(wantDoneEnd) {
		t.Errorf("done.Ended = %v, want %v", done.Ended, wantDoneEnd)
	}

	fut := roster.Agents[2]
	if fut.Status != agentpanel.Completed || fut.Ended.After(now) || !fut.Ended.Equal(now) {
		t.Errorf("future Ended not clamped to now: status=%q ended=%v now=%v", fut.Status, fut.Ended, now)
	}
}

func TestRejectsPathTraversalAndSymlinks(t *testing.T) {
	brain := t.TempDir()
	outside := t.TempDir()
	t.Setenv("DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR", brain)
	now := time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)

	// Target outside brain dir that symlinks point to.
	secretTranscript := filepath.Join(outside, "secret.jsonl")
	if err := os.WriteFile(secretTranscript, []byte(plannerLine("2026-12-21T19:59:00Z", "secret-model", 9999, 0)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outsideConv := filepath.Join(outside, "other")
	if err := os.MkdirAll(filepath.Join(outsideConv, ".system_generated", "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outsideConv, ".system_generated", "logs", "transcript.jsonl"),
		[]byte(plannerLine("2026-12-21T19:59:00Z", "outside-model", 1, 0)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Path traversal inputs must fail cleanly.
	for _, bad := range []string{"", ".", "..", "../other", "a/b", `a\b`} {
		if _, ok := ReadRoster(bad, now); ok {
			t.Errorf("ReadRoster(%q) succeeded, want false", bad)
		}
	}

	// Symlink transcript at root.
	symRootLogs := filepath.Join(brain, "sym-root", ".system_generated", "logs")
	if err := os.MkdirAll(symRootLogs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secretTranscript, filepath.Join(symRootLogs, "transcript.jsonl")); err != nil {
		t.Fatal(err)
	}
	if _, ok := ReadRoster("sym-root", now); ok {
		t.Error("ReadRoster followed symlinked root transcript")
	}

	// Symlink conversation directory.
	if err := os.Symlink(outsideConv, filepath.Join(brain, "sym-dir")); err != nil {
		t.Fatal(err)
	}
	if _, ok := ReadRoster("sym-dir", now); ok {
		t.Error("ReadRoster followed symlinked conversation directory")
	}
	if got := LatestConversation(now); got != "" {
		t.Errorf("LatestConversation = %q, want empty when only symlinks exist", got)
	}

	// Parent referencing traversal and symlinked child must skip both safely.
	writeRosterTranscript(t, brain, "safe-parent", now.Add(-time.Minute),
		plannerLine("2026-12-21T19:59:00Z", "model-safe", 100, 0),
		subagentLine("2026-12-21T19:59:01Z", "../other"),
		subagentLine("2026-12-21T19:59:02Z", "sym-child"),
	)
	symChildLogs := filepath.Join(brain, "sym-child", ".system_generated", "logs")
	if err := os.MkdirAll(symChildLogs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secretTranscript, filepath.Join(symChildLogs, "transcript.jsonl")); err != nil {
		t.Fatal(err)
	}
	roster, ok := ReadRoster("safe-parent", now)
	if !ok {
		t.Fatal("ReadRoster(safe-parent) failed")
	}
	if len(roster.Agents) != 0 {
		t.Errorf("expected 0 agents when children are traversal/symlink, got %+v", roster.Agents)
	}
}

func TestReadRosterHandlesHugeLinesOver64KiB(t *testing.T) {
	brain := t.TempDir()
	t.Setenv("DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR", brain)
	now := time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)

	hugePayload, _ := json.Marshal(map[string]any{
		"type":       "GENERIC",
		"created_at": "2026-12-21T19:50:05Z",
		"content":    strings.Repeat("A", 200<<10),
	})

	writeRosterTranscript(t, brain, "huge-parent", now.Add(-2*time.Minute),
		string(hugePayload),
		subagentLine("2026-12-21T19:51:00Z", "huge-child"),
		plannerLine("2026-12-21T19:58:00Z", "model-after-huge", 500, 100),
	)
	writeRosterTranscript(t, brain, "huge-child", now.Add(-2*time.Minute),
		string(hugePayload),
		plannerLine("2026-12-21T19:55:00Z", "model-child-after-huge", 8000, 4000),
	)

	roster, ok := ReadRoster("huge-parent", now)
	if !ok {
		t.Fatal("ReadRoster failed on huge lines")
	}
	if roster.RootModel != "model-after-huge" {
		t.Errorf("RootModel = %q, want %q", roster.RootModel, "model-after-huge")
	}
	if len(roster.Agents) != 1 {
		t.Fatalf("got %d agents, want 1", len(roster.Agents))
	}
	if roster.Agents[0].Model != "model-child-after-huge" || roster.Agents[0].PeakContext != 12000 {
		t.Errorf("child = %+v", roster.Agents[0])
	}
}
