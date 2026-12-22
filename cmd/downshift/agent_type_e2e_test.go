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
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/cursor"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// Every Claude Code decision records the subagent type as a label, so stats can
// say which kinds of spawn had no known baseline. A custom agent's own name must
// never reach the event log, which stats --export is built from.
func TestHookE2E_ClaudeCodeRecordsAgentTypeLabel(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	eventLog := filepath.Join(t.TempDir(), "events.jsonl")
	t.Setenv("DOWNSHIFT_EVENT_LOG", eventLog)
	frontierID := cmdCat.ModelFor("claude-code", core.TierFrontier).ID
	setSessionAllowlist(t, "claude-code", []string{
		cmdCat.ModelFor("claude-code", core.TierSmall).ID,
		cmdCat.ModelFor("claude-code", core.TierMid).ID,
		frontierID,
	})
	transcript := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(transcript, []byte(`{"type":"assistant","message":{"model":"`+frontierID+`","content":[]}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ input, want string }{
		{"Explore", "Explore"},
		{"Plan", "Plan"},
		{"general-purpose", "general-purpose"},
		{"", "unspecified"},
		{"acme-payments-auditor", "custom"},
	} {
		if err := os.WriteFile(eventLog, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		toolInput := map[string]any{"prompt": "rename the variable userId to userIdentifier"}
		if tc.input != "" {
			toolInput["subagent_type"] = tc.input
		}
		stdin, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Agent", "transcript_path": transcript, "tool_input": toolInput})
		captureStdout(func() {
			runHookAdapter(
				"claude-code",
				bytes.NewReader(stdin),
				func(b []byte) (claudecode.Event, error) { var e claudecode.Event; return e, json.Unmarshal(b, &e) },
				func(e claudecode.Event) (any, string, core.Decision) { return claudecode.Handle(e, cmdCat) },
				printAllow,
			)
		})
		raw, err := os.ReadFile(eventLog)
		if err != nil {
			t.Fatal(err)
		}
		var ev map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(raw), &ev); err != nil {
			t.Fatalf("%q: one event expected, got %q", tc.input, raw)
		}
		if ev["agent_type"] != tc.want {
			t.Errorf("subagent_type %q: agent_type = %v, want %q", tc.input, ev["agent_type"], tc.want)
		}
		if tc.want == "custom" && strings.Contains(string(raw), tc.input) {
			t.Errorf("the custom agent's name reached the event log: %s", raw)
		}
	}
}

// Harnesses that report no subagent type record none, and stay as before.
func TestHookE2E_CursorEventHasNoAgentType(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	eventLog := filepath.Join(t.TempDir(), "events.jsonl")
	t.Setenv("DOWNSHIFT_EVENT_LOG", eventLog)
	captureStdout(func() {
		runHookAdapter(
			"cursor",
			strings.NewReader(`{"hook_event_name":"preToolUse","tool_name":"Task","tool_input":{"task":"rename the userId variable to userIdentifier","model":"inherit"}}`),
			func(b []byte) (cursor.Event, error) { var e cursor.Event; return e, json.Unmarshal(b, &e) },
			func(e cursor.Event) (any, string, core.Decision) { return cursor.Handle(e, cmdCat) },
			printCursorAllow,
		)
	})
	raw, err := os.ReadFile(eventLog)
	if err != nil || len(bytes.TrimSpace(raw)) == 0 {
		t.Fatalf("the cursor hook should have recorded one event: %v %q", err, raw)
	}
	if strings.Contains(string(raw), "agent_type") {
		t.Errorf("cursor event should carry no agent_type: %s", raw)
	}
}

// Antigravity flat invoke_subagent routes AgentTypeHints when Model is inherited
// (without any [tier=small] prompt hint), keeps downshift-strong on frontier,
// and preserves explicit Model choices.
func TestHookE2E_AntigravityAgentTypeHints(t *testing.T) {
	smallID := cmdCat.ModelFor("antigravity", core.TierSmall).ID
	midID := cmdCat.ModelFor("antigravity", core.TierMid).ID
	frontierID := cmdCat.ModelFor("antigravity", core.TierFrontier).ID

	const unsurePrompt = "inspect how the router is wired"
	const complexPrompt = "Investigate why the report generation diverges between the EU and US regions, trace the root cause across the scheduler, the cache and the renderer, and weigh the architectural trade-offs of each fix"

	cases := []struct {
		name         string
		typeName     string
		model        string
		prompt       string
		wantModel    string
		wantTypeHint bool
		wantAgentDef bool
	}{
		{name: "research with inherit downshifts to flash_lite", typeName: "research", model: "inherit", prompt: unsurePrompt, wantModel: smallID, wantTypeHint: true},
		{name: "research with explicit [tier=mid] beats AgentTypeHints", typeName: "research", model: "inherit", prompt: "[tier=mid] " + unsurePrompt, wantModel: midID},
		{name: "downshift-strong with inherit stays on frontier", typeName: "downshift-strong", model: "inherit", prompt: unsurePrompt, wantModel: ""},
		{name: "research with explicit pro is preserved", typeName: "research", model: frontierID, prompt: unsurePrompt, wantModel: ""},
		{name: "research with COMPLEX prompt is kept", typeName: "research", model: "inherit", prompt: complexPrompt, wantModel: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testenv.SetHome(t, t.TempDir())
			eventLog := filepath.Join(t.TempDir(), "events.jsonl")
			t.Setenv("DOWNSHIFT_EVENT_LOG", eventLog)

			stdin, _ := json.Marshal(map[string]any{
				"session_models": []string{smallID, midID, frontierID},
				"modelName":      frontierID,
				"toolCall": map[string]any{
					"name": "invoke_subagent",
					"args": map[string]any{
						"TypeName": tc.typeName,
						"Role":     "Worker",
						"Prompt":   tc.prompt,
						"Model":    tc.model,
					},
				},
			})

			stdout := captureStdout(func() {
				runHookAdapter(
					"antigravity",
					bytes.NewReader(stdin),
					func(b []byte) (antigravity.Event, error) { var e antigravity.Event; return e, json.Unmarshal(b, &e) },
					func(e antigravity.Event) (any, string, core.Decision) { return antigravity.Handle(e, cmdCat) },
					printAllow,
				)
			})

			var ev map[string]any
			if raw, err := os.ReadFile(eventLog); err == nil && len(bytes.TrimSpace(raw)) > 0 {
				if err := json.Unmarshal(bytes.TrimSpace(raw), &ev); err != nil {
					t.Fatalf("unmarshal event %q: %v", raw, err)
				}
			}
			if got := hasCode(ev, "AGENT_TYPE_HINT"); got != tc.wantTypeHint {
				t.Errorf("AGENT_TYPE_HINT = %v, want %v (codes=%v)", got, tc.wantTypeHint, ev["reason_codes"])
			}
			if got := hasCode(ev, "AGENT_DEFAULT_TIER"); got != tc.wantAgentDef {
				t.Errorf("AGENT_DEFAULT_TIER = %v, want %v (codes=%v)", got, tc.wantAgentDef, ev["reason_codes"])
			}

			var out antigravity.Output
			if err := json.Unmarshal([]byte(stdout), &out); err != nil {
				t.Fatalf("unmarshal stdout %q: %v", stdout, err)
			}
			if tc.wantModel == "" {
				if len(out.Overwrite) != 0 {
					t.Errorf("expected no overwrite, got %s", out.Overwrite)
				}
				return
			}
			if len(out.Overwrite) == 0 {
				t.Fatalf("expected overwrite to %q, got none (stdout=%s)", tc.wantModel, stdout)
			}
			var args map[string]any
			if err := json.Unmarshal(out.Overwrite, &args); err != nil {
				t.Fatalf("unmarshal overwrite %s: %v", out.Overwrite, err)
			}
			if args["Model"] != tc.wantModel {
				t.Errorf("Model = %v, want %q", args["Model"], tc.wantModel)
			}
		})
	}
}
