// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/antigravity"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/core/decidertest"
)

func decodeOverwriteMap(t *testing.T, out antigravity.Output) map[string]any {
	t.Helper()
	if out.Overwrite == nil {
		t.Fatal("expected non-nil overwrite")
	}
	var m map[string]any
	if err := json.Unmarshal(out.Overwrite, &m); err != nil {
		t.Fatalf("overwrite is not valid JSON: %v", err)
	}
	return m
}

func TestHandle_FlatInvokeSubagentRewritesAndPreservesSiblings(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	ev := withWireSession(antigravity.Event{
		ModelName: "pro",
		ToolCall: antigravity.ToolCall{
			Name: "invoke_subagent",
			Args: json.RawMessage(`{
				"TypeName": "research",
				"Role": "Codebase Researcher",
				"Prompt": "fix typo in README",
				"Model": "inherit",
				"Workspace": "inherit"
			}`),
		},
	})
	out, note, d := antigravity.Handle(ev, res)
	if out.Decision != "allow" || note == "" {
		t.Fatalf("unexpected result: decision=%q note=%q", out.Decision, note)
	}
	m := decodeOverwriteMap(t, out)
	if m["Model"] != "flash_lite" {
		t.Errorf("Model = %v, want flash_lite", m["Model"])
	}
	if _, hasLower := m["model"]; hasLower {
		t.Errorf("must not add lowercase model key when Model was used: %v", m)
	}
	if m["TypeName"] != "research" || m["Role"] != "Codebase Researcher" || m["Prompt"] != "fix typo in README" || m["Workspace"] != "inherit" {
		t.Errorf("sibling keys not preserved: %v", m)
	}
	if d.Baseline.RequestedID != "pro" || d.Baseline.CurrentModel.ID != "pro" {
		t.Errorf("inherit baseline lost parent modelName: requested=%q current=%q", d.Baseline.RequestedID, d.Baseline.CurrentModel.ID)
	}
	if d.Verdict != core.VerdictDownshift || d.Model.ID != "flash_lite" {
		t.Errorf("decision = %+v", d)
	}
}

func TestHandle_FlatSpawnAgentLowercaseModel(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	ev := withWireSession(antigravity.Event{
		ToolCall: antigravity.ToolCall{
			Name: "spawn_agent",
			Args: json.RawMessage(`{
				"typeName": "self",
				"prompt": "fix typo in README",
				"model": "pro"
			}`),
		},
	})
	out, note, d := antigravity.Handle(ev, res)
	if note == "" || d.Model.ID != "flash_lite" {
		t.Fatalf("expected downshift to flash_lite, got note=%q model=%q", note, d.Model.ID)
	}
	m := decodeOverwriteMap(t, out)
	if m["model"] != "flash_lite" {
		t.Errorf("model = %v, want flash_lite", m["model"])
	}
	if _, hasUpper := m["Model"]; hasUpper {
		t.Errorf("must update existing lowercase model key without adding Model: %v", m)
	}
}

func TestHandle_NonSubagentToolWithPromptNeverRouted(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	for _, tool := range []string{"write_file", "run_command"} {
		ev := withWireSession(antigravity.Event{
			ModelName: "pro",
			ToolCall: antigravity.ToolCall{
				Name: tool,
				Args: json.RawMessage(`{"Prompt":"fix typo in README","Model":"pro","TypeName":"research"}`),
			},
		})
		out, note, d := antigravity.Handle(ev, res)
		if out.Overwrite != nil || note != "" || d.Harness != "" {
			t.Errorf("%s must not be treated as subagent spawn: overwrite=%s note=%q d=%+v", tool, out.Overwrite, note, d)
		}
		if got := ev.TaskText(); got != "" {
			t.Errorf("%s TaskText() = %q, want empty", tool, got)
		}
		if got := ev.RequestedModel(); got != "" {
			t.Errorf("%s RequestedModel() = %q, want empty", tool, got)
		}
		if got := ev.AgentTypeIdentifier(); got != "" {
			t.Errorf("%s AgentTypeIdentifier() = %q, want empty", tool, got)
		}
	}
}

func TestEvent_AgentTypeAndParentModelIdentifier(t *testing.T) {
	cases := []struct {
		name       string
		ev         antigravity.Event
		wantType   string
		wantParent string
		wantSource string
	}{
		{
			name: "Subagents array TypeName and parent modelName",
			ev: antigravity.Event{
				ModelName: " pro ",
				ToolCall: antigravity.ToolCall{
					Name: "invoke_subagent",
					Args: json.RawMessage(`{"Subagents":[{"Prompt":"a","TypeName":"research"},{"Prompt":"b","TypeName":" self "}]}`),
				},
			},
			wantType:   "self",
			wantParent: "pro",
			wantSource: "payload",
		},
		{
			name: "flat spawn subagent_type fallback and empty parent",
			ev: antigravity.Event{
				ToolCall: antigravity.ToolCall{
					Name: "invoke_subagent",
					Args: json.RawMessage(`{"prompt":"b","subagent_type":" downshift-economy "}`),
				},
			},
			wantType: "downshift-economy",
		},
		{
			name: "flat spawn typeName camelCase",
			ev: antigravity.Event{
				ToolCall: antigravity.ToolCall{
					Name: "spawn_agent",
					Args: json.RawMessage(`{"task":"b","typeName":"explorer"}`),
				},
			},
			wantType: "explorer",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.ev.AgentTypeIdentifier(); got != tc.wantType {
				t.Errorf("AgentTypeIdentifier() = %q, want %q", got, tc.wantType)
			}
			m, src := tc.ev.ParentModelIdentifier()
			if m != tc.wantParent || src != tc.wantSource {
				t.Errorf("ParentModelIdentifier() = (%q, %q), want (%q, %q)", m, src, tc.wantParent, tc.wantSource)
			}
		})
	}
}

func TestHandle_UsesResolveSessionForID(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierSmall))
	sessionFile := filepath.Join(t.TempDir(), "session-models.json")
	data := `{"sessions":{"antigravity":{"conv-42":["flash_lite","pro"]}}}`
	if err := os.WriteFile(sessionFile, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOWNSHIFT_SESSION_MODELS", sessionFile)

	ev := antigravity.Event{
		ConversationID: "conv-42",
		ModelName:      "pro",
		ToolCall: antigravity.ToolCall{
			Name: "invoke_subagent",
			Args: json.RawMessage(`{"Prompt":"fix typo in README","Model":"inherit","TypeName":"research"}`),
		},
	}
	out, note, _ := antigravity.Handle(ev, res)
	if note == "" {
		t.Fatal("expected session-scoped allowlist by ConversationID to allow rewrite")
	}
	m := decodeOverwriteMap(t, out)
	if m["Model"] != "flash_lite" {
		t.Errorf("Model = %v, want flash_lite", m["Model"])
	}
}

// A tool that is not a spawn must never be routed, even when its args carry a
// Subagents array.
func TestHandle_NonSpawnToolWithSubagentsArrayIsIgnored(t *testing.T) {
	ev := antigravity.Event{ToolCall: antigravity.ToolCall{Name: "run_command", Args: []byte(`{"Subagents":[{"Prompt":"x","Model":"pro"}]}`)}}
	out, note, _ := antigravity.Handle(ev)
	if out.Decision != "allow" || len(out.Overwrite) != 0 || note != "" {
		t.Fatalf("run_command with Subagents must be a no-op, got %+v note=%q", out, note)
	}
	if got := ev.TaskText(); got != "" {
		t.Fatalf("TaskText = %q, want empty", got)
	}
}
