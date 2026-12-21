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

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/antigravity"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/core/decidertest"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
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

// Antigravity reads ContextTokens from its transcript and records the peak
// band state without adding undocumented wire fields (CanReturnNote is false).
func TestContextPeakNote_AntigravityRecordsBandWithoutWireFields(t *testing.T) {
	decidertest.Use(t, decidertest.Keep())
	testenv.SetHome(t, t.TempDir())
	stateDir := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", stateDir)
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	t.Setenv(contextpeak.ThresholdEnv, "1000")
	t.Setenv(contextpeak.NudgeEnv, "")

	small := cmdCat.ModelFor("antigravity", core.TierSmall).ID
	mid := cmdCat.ModelFor("antigravity", core.TierMid).ID
	frontier := cmdCat.ModelFor("antigravity", core.TierFrontier).ID
	setSessionAllowlist(t, "antigravity", []string{small, mid, frontier})

	runAntigravitySpawn := func(session string, inputTokens, cacheReadTokens int) map[string]any {
		t.Helper()
		row, _ := json.Marshal(map[string]any{
			"type": "PLANNER_RESPONSE", "input_tokens": inputTokens, "cache_read_tokens": cacheReadTokens,
		})
		transcript := filepath.Join(t.TempDir(), "transcript.jsonl")
		if err := os.WriteFile(transcript, append(row, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		stdin, _ := json.Marshal(map[string]any{
			"conversationId": session,
			"transcriptPath": transcript,
			"toolCall": map[string]any{
				"name": "invoke_subagent",
				"args": map[string]any{"Subagents": []any{
					map[string]any{"Prompt": "rename the variable a to b", "Model": mid},
				}},
			},
		})
		stdout := captureStdout(func() {
			runHookAdapter("antigravity", bytes.NewReader(stdin),
				func(b []byte) (antigravity.Event, error) { var e antigravity.Event; return e, json.Unmarshal(b, &e) },
				func(e antigravity.Event) (any, string, core.Decision) { return antigravity.Handle(e, cmdCat) },
				printAllow)
		})
		var wire map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &wire); err != nil {
			t.Fatalf("answer %q is not JSON: %v", stdout, err)
		}
		for k := range wire {
			if k != "decision" && k != "overwrite" {
				t.Fatalf("unexpected wire key %q in %v", k, wire)
			}
		}
		return wire
	}

	readBand := func(session string) int64 {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(stateDir, contextPeakStateFile))
		if err != nil {
			if os.IsNotExist(err) {
				return 0
			}
			t.Fatal(err)
		}
		var state map[string]contextPeakEntry
		if err := json.Unmarshal(raw, &state); err != nil {
			t.Fatal(err)
		}
		return state["antigravity/"+telemetry.HashSessionID(session)].Band
	}

	runAntigravitySpawn("ag-peak", 500, 400) // 900 < 1000
	if b := readBand("ag-peak"); b != 0 {
		t.Fatalf("under threshold: band = %d, want 0", b)
	}
	runAntigravitySpawn("ag-peak", 700, 800) // 1500 -> band 1
	if b := readBand("ag-peak"); b != 1 {
		t.Fatalf("over threshold: band = %d, want 1", b)
	}
	runAntigravitySpawn("ag-peak", 1000, 1100) // 2100 -> band 2
	if b := readBand("ag-peak"); b != 2 {
		t.Fatalf("next step: band = %d, want 2", b)
	}
}

func TestContextPeakNote_AntigravityPreInvocation(t *testing.T) {
	decidertest.Use(t, decidertest.Keep())
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	t.Setenv(contextpeak.ThresholdEnv, "1000")
	t.Setenv(contextpeak.NudgeEnv, "")

	runPreInvocation := func(session string, invocationNum, inputTokens, cacheReadTokens int) string {
		t.Helper()
		row, _ := json.Marshal(map[string]any{
			"type": "PLANNER_RESPONSE", "input_tokens": inputTokens, "cache_read_tokens": cacheReadTokens,
		})
		transcript := filepath.Join(t.TempDir(), "transcript.jsonl")
		if err := os.WriteFile(transcript, append(row, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		stdin, _ := json.Marshal(map[string]any{
			"hookEventName":  "PreInvocation",
			"invocationNum":  invocationNum,
			"conversationId": session,
			"transcriptPath": transcript,
			"modelName":      "gemini-4-hydrogen",
		})
		var rc int
		stdout := captureStdout(func() {
			rc = harnessRegistry["antigravity"].Hook(bytes.NewReader(stdin), cmdCat)
		})
		if rc != 0 {
			t.Fatalf("Hook returned exit %d, want 0", rc)
		}
		return strings.TrimSpace(stdout)
	}

	assertEmpty := func(label, out string) {
		t.Helper()
		if out != "{}" {
			t.Fatalf("%s: got %s, want {}", label, out)
		}
	}
	assertInjectedNote := func(label, out string) {
		t.Helper()
		var wire map[string]any
		if err := json.Unmarshal([]byte(out), &wire); err != nil {
			t.Fatalf("%s: invalid JSON %q: %v", label, out, err)
		}
		if len(wire) != 1 {
			t.Fatalf("%s: unexpected top-level keys in %s", label, out)
		}
		steps, ok := wire["injectSteps"].([]any)
		if !ok || len(steps) != 1 {
			t.Fatalf("%s: injectSteps = %v", label, wire["injectSteps"])
		}
		step := steps[0].(map[string]any)
		msgObj, ok := step["systemMessage"].(map[string]any)
		if !ok {
			t.Fatalf("%s: systemMessage is not an object: %v", label, step["systemMessage"])
		}
		note, _ := msgObj["systemMessage"].(string)
		if !strings.Contains(note, peakNoteMark) {
			t.Fatalf("%s: note %q missing %q", label, note, peakNoteMark)
		}
	}

	assertEmpty("under threshold", runPreInvocation("ag-pre-1", 1, 500, 400))
	assertInjectedNote("over threshold", runPreInvocation("ag-pre-1", 2, 700, 800))
	assertEmpty("repeat in same band", runPreInvocation("ag-pre-1", 3, 900, 900))
	assertInjectedNote("next band", runPreInvocation("ag-pre-1", 4, 1000, 1100))

	t.Setenv(contextpeak.NudgeEnv, "0")
	assertEmpty("opt-out", runPreInvocation("ag-pre-off", 1, 2000, 2000))
}
