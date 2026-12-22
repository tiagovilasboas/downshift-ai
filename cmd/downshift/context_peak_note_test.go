// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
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
	return spawnFrom(t, "", session, ctx, tier)
}

// spawnFrom is spawnWithContext for a spawn issued by subagent agentID ("" for
// the main session): Claude Code hands both the main session's transcript.
func spawnFrom(t *testing.T, agentID, session string, ctx int, tier core.Tier) (note string, updated bool) {
	t.Helper()
	row, _ := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{
		"id": "m", "model": "claude-test", "usage": map[string]any{"input_tokens": ctx, "output_tokens": 1},
	}})
	transcript := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(transcript, append(row, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	stdin, _ := json.Marshal(map[string]any{
		"hook_event_name": "PreToolUse", "tool_name": "Agent", "session_id": session, "transcript_path": transcript, "agent_id": agentID,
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

// lastReasonCodes is the reason codes of the newest event in the log.
func lastReasonCodes(t *testing.T) []string {
	t.Helper()
	events, err := telemetry.ReadEvents()
	if err != nil || len(events) == 0 {
		t.Fatalf("events = %d, %v", len(events), err)
	}
	return events[len(events)-1].ReasonCodes
}

// A subagent's spawn reads the main session's transcript: it gets no note and
// leaves the step for the orchestrator's own next spawn.
func TestContextPeakNote_NestedSpawnLeavesTheStep(t *testing.T) {
	contextPeakEnv(t, decidertest.Keep())
	if note, _ := spawnFrom(t, "agent-1", "s-nest", 1500, core.TierMid); note != "" {
		t.Fatalf("a subagent got the orchestrator's note: %q", note)
	}
	if slices.Contains(lastReasonCodes(t), telemetry.ReasonContextPeak) {
		t.Fatal("a nested spawn recorded the orchestrator's crossing")
	}
	if note, _ := spawnWithContext(t, "s-nest", 1500, core.TierMid); !strings.Contains(note, peakNoteMark) {
		t.Fatalf("orchestrator: note %q, want its own note", note)
	}
}

// Where the note is shown, the decision event does not repeat it as a code.
func TestContextPeakNote_ShownNoteLeavesNoCode(t *testing.T) {
	contextPeakEnv(t, decidertest.Keep())
	for i, tc := range []struct {
		ctx  int
		want bool
	}{{900, false}, {1500, true}, {1900, false}, {2100, true}} {
		note, _ := spawnWithContext(t, "s-code", tc.ctx, core.TierMid)
		if codes := lastReasonCodes(t); (note != "") != tc.want || slices.Contains(codes, telemetry.ReasonContextPeak) {
			t.Fatalf("spawn %d at %d tokens: note %q, codes %v; want note %v and no code beside it", i, tc.ctx, note, codes, tc.want)
		}
	}
}

// Codex reads its rollout; it returns no note (CanReturnNote is false), so the
// reason code is what the user can see.
func TestContextPeakNote_CodexRecordsTheCrossing(t *testing.T) {
	contextPeakEnv(t, decidertest.Keep())
	mid := cmdCat.ModelFor("codex", core.TierMid).ID
	setSessionAllowlist(t, "codex", []string{mid})
	rollout := filepath.Join(t.TempDir(), "rollout.jsonl")
	row := `{"type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":1500,"cached_input_tokens":1400}}}}`
	if err := os.WriteFile(rollout, []byte(row+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(agentID string) string {
		stdin, _ := json.Marshal(map[string]any{
			"hook_event_name": "PreToolUse", "tool_name": "spawn_agent", "session_id": "cx", "transcript_path": rollout,
			"agent_id": agentID, "tool_input": map[string]any{"message": "rename the variable a to b", "model": mid},
		})
		return captureStdout(func() {
			runHookAdapter("codex", bytes.NewReader(stdin),
				func(b []byte) (codex.Event, error) { var e codex.Event; return e, json.Unmarshal(b, &e) },
				func(e codex.Event) (any, string, core.Decision) { return codex.Handle(e, cmdCat) },
				printAllow)
		})
	}
	for i, tc := range []struct {
		agent string
		want  bool
	}{{"child", false}, {"", true}, {"", false}} {
		if out := run(tc.agent); strings.Contains(out, peakNoteMark) {
			t.Fatalf("Codex answer carries an unprobed note: %s", out)
		}
		if got := slices.Contains(lastReasonCodes(t), telemetry.ReasonContextPeak); got != tc.want {
			t.Fatalf("spawn %d: crossing recorded = %v, want %v", i, got, tc.want)
		}
	}
}

// Antigravity carries the note on PreInvocation: a spawn that sees the same
// context first must not use up the step, or the note is never shown.
func TestContextPeakNote_AntigravitySpawnLeavesTheStepToPreInvocation(t *testing.T) {
	contextPeakEnv(t, decidertest.Keep())
	mid := cmdCat.ModelFor("antigravity", core.TierMid).ID
	setSessionAllowlist(t, "antigravity", []string{mid})
	transcript := filepath.Join(t.TempDir(), "transcript.jsonl")
	if err := os.WriteFile(transcript, []byte(`{"type":"PLANNER_RESPONSE","input_tokens":700,"cache_read_tokens":800}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(payload map[string]any) string {
		payload["conversationId"], payload["transcriptPath"] = "ag-both", transcript
		stdin, _ := json.Marshal(payload)
		return captureStdout(func() { harnessRegistry["antigravity"].Hook(bytes.NewReader(stdin), cmdCat) })
	}
	spawn := run(map[string]any{"toolCall": map[string]any{"name": "invoke_subagent",
		"args": map[string]any{"Subagents": []any{map[string]any{"Prompt": "rename the variable a to b", "Model": mid}}}}})
	if strings.Contains(spawn, peakNoteMark) || slices.Contains(lastReasonCodes(t), telemetry.ReasonContextPeak) {
		t.Fatalf("the spawn answered with the note or recorded the step: %s", spawn)
	}
	pre := map[string]any{"hookEventName": "PreInvocation"}
	if out := run(pre); !strings.Contains(out, peakNoteMark) {
		t.Fatalf("PreInvocation after the spawn = %s, want the note", out)
	}
	if out := strings.TrimSpace(run(pre)); out != "{}" {
		t.Fatalf("same step again = %s, want {}", out)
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

func TestAntigravityOversizedPayloadFailOpenSchema(t *testing.T) {
	decidertest.Use(t, decidertest.Keep())
	testenv.SetHome(t, t.TempDir())
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))

	big := strings.Repeat("x", (1<<20)+1024)
	prePayload := `{"hookEventName":"PreInvocation","pad":"` + big + `"}`
	preOut := strings.TrimSpace(captureStdout(func() {
		harnessRegistry["antigravity"].Hook(strings.NewReader(prePayload), cmdCat)
	}))
	if preOut != "{}" {
		t.Fatalf("oversized PreInvocation output = %q, want {}", preOut)
	}

	toolPayload := `{"toolCall":{"name":"invoke_subagent"},"pad":"` + big + `"}`
	toolOut := strings.TrimSpace(captureStdout(func() {
		harnessRegistry["antigravity"].Hook(strings.NewReader(toolPayload), cmdCat)
	}))
	if toolOut != `{"decision":"allow"}` {
		t.Fatalf("oversized PreToolUse output = %q, want {\"decision\":\"allow\"}", toolOut)
	}
}

func TestNoteOrNoneSurvivesAPanic(t *testing.T) {
	if got := noteOrNone(func() string { panic("broken transcript") }); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := noteOrNone(func() string { return "note" }); got != "note" {
		t.Fatalf("got %q", got)
	}
}
