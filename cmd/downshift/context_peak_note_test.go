// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/core/decidertest"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

const peakNoteMark = "this session's context is"

// contextPeakEnv isolates every state path and sets a 1000-token threshold.
func contextPeakEnv(t *testing.T, d core.Decider) {
	t.Helper()
	decidertest.Use(t, d)
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	t.Setenv(contextpeak.ThresholdEnv, "1000")
	t.Setenv(contextpeak.NudgeEnv, "")
	setSessionAllowlist(t, "claude-code", []string{
		cmdCat.ModelFor("claude-code", core.TierSmall).ID,
		cmdCat.ModelFor("claude-code", core.TierMid).ID,
		cmdCat.ModelFor("claude-code", core.TierFrontier).ID,
	})
}

// spawnWithContext runs the shared runner for one Claude Code spawn whose
// parent transcript reports ctx tokens, and returns the decoded answer.
func spawnWithContext(t *testing.T, session string, ctx int, tier core.Tier) (note string, updated bool) {
	t.Helper()
	row, _ := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{
		"id": "m", "model": "claude-test", "usage": map[string]any{"input_tokens": ctx, "output_tokens": 1},
	}})
	transcript := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(transcript, append(row, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	stdin, _ := json.Marshal(map[string]any{
		"hook_event_name": "PreToolUse", "tool_name": "Agent", "session_id": session, "transcript_path": transcript,
		"tool_input": map[string]any{"prompt": "rename the variable a to b", "model": cmdCat.ModelFor("claude-code", tier).ID},
	})
	stdout := captureStdout(func() {
		runHookAdapter("claude-code", bytes.NewReader(stdin),
			func(b []byte) (claudecode.Event, error) { var e claudecode.Event; return e, json.Unmarshal(b, &e) },
			func(e claudecode.Event) (any, string, core.Decision) { return claudecode.Handle(e, cmdCat) },
			printAllow)
	})
	var answer struct {
		Hook struct {
			Context string          `json:"additionalContext"`
			Updated json.RawMessage `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &answer); err != nil {
		t.Fatalf("answer %q is not JSON: %v", stdout, err)
	}
	return answer.Hook.Context, len(answer.Hook.Updated) > 0
}

func TestContextPeakNote_OncePerThresholdStep(t *testing.T) {
	contextPeakEnv(t, decidertest.Keep())
	if note, _ := spawnWithContext(t, "s-peak", 900, core.TierMid); note != "" {
		t.Fatalf("under the threshold: note %q, want none", note)
	}
	if note, _ := spawnWithContext(t, "s-peak", 1500, core.TierMid); note != contextpeak.OrchestratorNote(1500) {
		t.Fatalf("over the threshold: note %q, want the orchestrator note", note)
	}
	if note, _ := spawnWithContext(t, "s-peak", 1900, core.TierMid); note != "" {
		t.Fatalf("same step again: note %q, want none", note)
	}
	if note, _ := spawnWithContext(t, "s-peak", 2100, core.TierMid); !strings.Contains(note, peakNoteMark) {
		t.Fatalf("next step: note %q, want the orchestrator note", note)
	}
	if note, _ := spawnWithContext(t, "s-other", 1500, core.TierMid); !strings.Contains(note, peakNoteMark) {
		t.Fatalf("another session: note %q, want its own note", note)
	}
}

func TestContextPeakNote_OptOut(t *testing.T) {
	contextPeakEnv(t, decidertest.Keep())
	t.Setenv(contextpeak.NudgeEnv, "0")
	if note, _ := spawnWithContext(t, "s-off", 5000, core.TierMid); note != "" {
		t.Fatalf("DOWNSHIFT_CONTEXT_PEAK_NUDGE=0: note %q, want none", note)
	}
}

// An advice the decision already carries stays first; the context note follows.
func TestContextPeakNote_KeepsExistingAdvice(t *testing.T) {
	contextPeakEnv(t, decidertest.Mark(decidertest.Keep(), func(d *core.Decision) { d.Advice = core.AdviceComplexOnSmall }))
	note, _ := spawnWithContext(t, "s-advice", 1500, core.TierSmall)
	lines := strings.Split(note, "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "reads as complex") || !strings.Contains(lines[1], peakNoteMark) {
		t.Fatalf("note %q, want the advice then the context note", note)
	}
}

// A rewritten spawn keeps its updated input and still carries the note.
func TestContextPeakNote_OnRewrite(t *testing.T) {
	contextPeakEnv(t, decidertest.Tier(core.TierSmall))
	note, updated := spawnWithContext(t, "s-rewrite", 1500, core.TierFrontier)
	if !updated || !strings.Contains(note, peakNoteMark) {
		t.Fatalf("rewrite: updated=%v note %q, want both", updated, note)
	}
}

func TestContextPeakNote_SubagentLine(t *testing.T) {
	for _, tc := range []struct {
		name, threshold, nudge string
		want                   bool
	}{
		{"over", "1000", "", true},
		{"under", "1000000", "", false},
		{"off", "1000", "0", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, small, frontier := childLineEnv(t)
			t.Setenv(contextpeak.ThresholdEnv, tc.threshold)
			t.Setenv(contextpeak.NudgeEnv, tc.nudge)
			spawn(t, small, frontier)
			stdout, _ := runStop(stopRaw(childTranscript(t, small, 300000, 20000)))
			msg := systemMessage(t, stdout)
			if got := strings.Contains(msg, "this subagent's context peaked at ~300k"); got != tc.want {
				t.Fatalf("line %q: note %v, want %v", msg, got, tc.want)
			}
			if strings.Contains(msg, "\n") {
				t.Fatalf("line must stay one line: %q", msg)
			}
		})
	}
}
