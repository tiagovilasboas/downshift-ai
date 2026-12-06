// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package mainwork

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

type nudgeTestCatalog struct{}

func (nudgeTestCatalog) Lookup(_, id string) (string, int, bool) {
	switch id {
	case "frontier-model":
		return id, telemetry.TierRankFrontier, true
	case "mid-model":
		return id, telemetry.TierRankMid, true
	case "small-model":
		return id, telemetry.TierRankSmall, true
	default:
		return "", 0, false
	}
}

func (nudgeTestCatalog) IsExactID(string, string) bool  { return false }
func (nudgeTestCatalog) GatewayTier(string) (int, bool) { return 0, false }

func setupNudgeTestEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(dir, "events.jsonl"))
	prev := telemetry.DirectionCatalog
	telemetry.DirectionCatalog = nudgeTestCatalog{}
	t.Cleanup(func() { telemetry.DirectionCatalog = prev })
	return dir
}

func TestObserveAndNudge_FrontierNudgesOnceAtThreshold(t *testing.T) {
	dir := setupNudgeTestEnv(t)
	call := Call{Harness: "claude-code", Tool: "Read", Session: "sess-1", SessionModel: "frontier-model"}

	for i := 1; i < defaultNudgeThreshold; i++ {
		if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got != "" {
			t.Fatalf("call %d returned unexpected nudge: %q", i, got)
		}
	}
	got := ObserveAndNudge(call, core.ClaudeCodeCaps)
	if got == "" || !strings.Contains(got, "[tier=small]") {
		t.Fatalf("call %d = %q, want non-empty nudge mentioning [tier=small]", defaultNudgeThreshold, got)
	}
	for i := 0; i < 3; i++ {
		if again := ObserveAndNudge(call, core.ClaudeCodeCaps); again != "" {
			t.Fatalf("subsequent call returned nudge again: %q", again)
		}
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, nudgeStateFile))
		if err != nil {
			t.Fatalf("stat state file: %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("state file mode = %o, want 0600", perm)
		}
	}
}

func TestObserveAndNudge_ConfiguredThreshold(t *testing.T) {
	setupNudgeTestEnv(t)
	t.Setenv(nudgeThresholdEnv, "3")
	call := Call{Harness: "claude-code", Tool: "Grep", Session: "sess-cfg", SessionModel: "frontier-model"}

	for i := 1; i <= 2; i++ {
		if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got != "" {
			t.Fatalf("call %d = %q, want empty", i, got)
		}
	}
	if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got == "" {
		t.Fatal("call 3 did not emit nudge")
	}
	if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got != "" {
		t.Fatalf("call 4 = %q, want empty", got)
	}
}

func TestObserveAndNudge_NonFrontierAndSubagentNeverNudge(t *testing.T) {
	setupNudgeTestEnv(t)
	t.Setenv(nudgeThresholdEnv, "2")

	for _, model := range []string{"mid-model", "small-model", ""} {
		call := Call{Harness: "claude-code", Tool: "Bash", Session: "sess-" + model, SessionModel: model}
		for i := 0; i < 4; i++ {
			if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got != "" {
				t.Fatalf("model %q call %d nudged: %q", model, i+1, got)
			}
		}
	}

	sub := Call{Harness: "claude-code", Tool: "Read", Session: "sess-sub", Subagent: true, SessionModel: "frontier-model"}
	for i := 0; i < 4; i++ {
		if got := ObserveAndNudge(sub, core.ClaudeCodeCaps); got != "" {
			t.Fatalf("subagent call %d nudged: %q", i+1, got)
		}
	}
}

func TestObserveAndNudge_SessionWithDelegationNeverNudges(t *testing.T) {
	dir := setupNudgeTestEnv(t)
	t.Setenv(nudgeThresholdEnv, "2")
	logPath := filepath.Join(dir, "events.jsonl")
	if err := telemetry.AppendTo(logPath, telemetry.Event{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Harness:   "claude-code",
		SessionID: "sess-delegated",
		Outcome:   telemetry.OutcomeRewriteEmitted,
	}); err != nil {
		t.Fatal(err)
	}

	call := Call{Harness: "claude-code", Tool: "Read", Session: "sess-delegated", SessionModel: "frontier-model"}
	for i := 0; i < 4; i++ {
		if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got != "" {
			t.Fatalf("delegated session call %d nudged: %q", i+1, got)
		}
	}
}

func TestObserveAndNudge_OptOutDisablesNudge(t *testing.T) {
	setupNudgeTestEnv(t)
	t.Setenv(nudgeThresholdEnv, "1")
	t.Setenv(nudgeOptOutEnv, "0")

	call := Call{Harness: "claude-code", Tool: "Read", Session: "sess-off", SessionModel: "frontier-model"}
	if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got != "" {
		t.Fatalf("opt-out enabled but got nudge: %q", got)
	}
}

func TestObserveAndNudge_EmptySessionModelFallsBackToEventLog(t *testing.T) {
	dir := setupNudgeTestEnv(t)
	t.Setenv(nudgeThresholdEnv, "2")
	logPath := filepath.Join(dir, "events.jsonl")
	// Skill-used row is not a decision row, so it does not count as delegation,
	// while a non-decision row with ParentModel is still picked up by sessionFrontier.
	if err := telemetry.AppendTo(logPath, telemetry.Event{
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Harness:     "claude-code",
		SessionID:   "sess-fallback",
		ParentModel: "frontier-model",
		Outcome:     telemetry.OutcomeSkillUsed,
	}); err != nil {
		t.Fatal(err)
	}

	call := Call{Harness: "claude-code", Tool: "Glob", Session: "sess-fallback"}
	if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got != "" {
		t.Fatalf("call 1 = %q, want empty", got)
	}
	if got := ObserveAndNudge(call, core.ClaudeCodeCaps); got == "" {
		t.Fatal("call 2 did not nudge via sessionFrontier fallback")
	}
}

func TestPruneNudgeState_CapsSize(t *testing.T) {
	state := map[string]nudgeEntry{}
	for i := 0; i < maxNudgeSessions+25; i++ {
		state[fmt.Sprintf("claude-code/s-%d", i)] = nudgeEntry{Count: 1, UpdatedAt: int64(i)}
	}
	keep := "claude-code/s-0"
	pruneNudgeState(state, keep)
	if len(state) != maxNudgeSessions {
		t.Fatalf("len(state) = %d, want %d", len(state), maxNudgeSessions)
	}
	if _, ok := state[keep]; !ok {
		t.Fatal("keepKey was evicted")
	}
}
