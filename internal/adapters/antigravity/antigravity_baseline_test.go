// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity_test

import (
	"encoding/json"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/antigravity"
)

// Characterization: the requested model is the Model of the target subagent
// (last Subagents[] entry with a Prompt, or flat args on a subagent tool).
// When Model is absent or "inherit", a non-empty parent modelName resolves it;
// otherwise "inherit" passes through and an absent Model stays empty.
func TestRequestedModel_Baseline(t *testing.T) {
	cases := []struct {
		name      string
		toolName  string
		modelName string
		args      string
		want      string
	}{
		{name: "single subagent", toolName: "invoke_subagent", args: `{"Subagents":[{"Prompt":"p","Model":"pro"}]}`, want: "pro"},
		{name: "last subagent with prompt wins", toolName: "invoke_subagent", args: `{"Subagents":[{"Prompt":"a","Model":"flash_lite"},{"Prompt":"b","Model":"pro"}]}`, want: "pro"},
		{name: "trailing subagent without prompt is skipped", toolName: "invoke_subagent", args: `{"Subagents":[{"Prompt":"a","Model":"pro"},{"Model":"flash_lite"}]}`, want: "pro"},
		{name: "last with prompt but no Model resets to empty", toolName: "invoke_subagent", args: `{"Subagents":[{"Prompt":"a","Model":"pro"},{"Prompt":"b"}]}`, want: ""},
		{name: "inherit passes through when parent modelName is empty", toolName: "invoke_subagent", args: `{"Subagents":[{"Prompt":"p","Model":"inherit"}]}`, want: "inherit"},
		{name: "absent Model when parent modelName is empty", toolName: "invoke_subagent", args: `{"Subagents":[{"Prompt":"p"}]}`, want: ""},
		{name: "inherit falls back to parent modelName", toolName: "invoke_subagent", modelName: "pro", args: `{"Subagents":[{"Prompt":"p","Model":"inherit"}]}`, want: "pro"},
		{name: "absent Model falls back to parent modelName", toolName: "invoke_subagent", modelName: " pro ", args: `{"Subagents":[{"Prompt":"p"}]}`, want: "pro"},
		{name: "explicit child Model beats parent modelName", toolName: "invoke_subagent", modelName: "pro", args: `{"Subagents":[{"Prompt":"p","Model":"flash"}]}`, want: "flash"},
		{name: "flat invoke_subagent", toolName: "invoke_subagent", args: `{"Prompt":"p","Model":"pro"}`, want: "pro"},
		{name: "flat invoke_subagent inherit falls back to parent modelName", toolName: "invoke_subagent", modelName: "pro", args: `{"Prompt":"p","Model":"inherit"}`, want: "pro"},
		{name: "flat spawn_agent absent Model falls back to parent modelName", toolName: "spawn_agent", modelName: "pro", args: `{"Prompt":"p"}`, want: "pro"},
		{name: "non-subagent tool ignored even with Prompt and Model", toolName: "write_file", modelName: "pro", args: `{"Prompt":"p","Model":"pro"}`, want: ""},
		{name: "subagent tool without prompt ignored", toolName: "invoke_subagent", modelName: "pro", args: `{"Model":"pro"}`, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := antigravity.Event{
				ModelName: tc.modelName,
				ToolCall:  antigravity.ToolCall{Name: tc.toolName, Args: json.RawMessage(tc.args)},
			}
			if got := ev.RequestedModel(); got != tc.want {
				t.Fatalf("RequestedModel() = %q, want %q", got, tc.want)
			}
		})
	}
}

// With several subagents, one routing row describes one child: the last one that
// has a Prompt. The task text, the requested model and the decision must all be
// about that same child, or the row pairs one task with another child's tier.
func TestDecidedSubagentIsTheSameForTextModelAndDecision(t *testing.T) {
	const trivial = "fix typo in README"
	const heavy = "rearchitect the distributed consensus protocol and multi-region database replication"
	for _, tc := range []struct {
		name, args, wantText, wantModel string
	}{
		{"last child decides", `{"Subagents":[{"Prompt":"` + trivial + `","Model":"flash"},{"Prompt":"` + heavy + `","Model":"pro"}]}`, heavy, "pro"},
		{"last child with no Model: unknown, not the earlier one's", `{"Subagents":[{"Prompt":"` + trivial + `","Model":"flash"},{"Prompt":"` + heavy + `"}]}`, heavy, ""},
		{"a trailing child with no Prompt is skipped", `{"Subagents":[{"Prompt":"` + heavy + `","Model":"pro"},{"Model":"flash"}]}`, heavy, "pro"},
		{"one child", `{"Subagents":[{"Prompt":"` + trivial + `","Model":"flash"}]}`, trivial, "flash"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ev := antigravity.Event{ToolCall: antigravity.ToolCall{Name: "invoke_subagent", Args: json.RawMessage(tc.args)}}
			if got := ev.TaskText(); got != tc.wantText {
				t.Errorf("TaskText() = %q, want %q", got, tc.wantText)
			}
			if got := ev.RequestedModel(); got != tc.wantModel {
				t.Errorf("RequestedModel() = %q, want %q", got, tc.wantModel)
			}
		})
	}
}
