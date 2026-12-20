// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"encoding/json"
	"testing"
)

// The vendor hooks page (see the maintainer's private research notes)
// documents these camelCase PreToolUse fields. Unknown documented fields must
// not break parsing, and the project dir must come from workspacePaths.
func TestEvent_ParsesDocumentedPreToolUseFields(t *testing.T) {
	raw := `{
	  "toolCall": {"name": "invoke_subagent", "args": {"Subagents": [{"Prompt": "rename a variable"}]}},
	  "stepIdx": 3,
	  "conversationId": "c-1",
	  "workspacePaths": ["/work/proj"],
	  "transcriptPath": "/tmp/t.jsonl",
	  "artifactDirectoryPath": "/tmp/a",
	  "modelName": "parent-model"
	}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ev.ToolCall.Name != "invoke_subagent" {
		t.Errorf("tool name = %q", ev.ToolCall.Name)
	}
	if got := ev.ProjectDir(); got != "/work/proj" {
		t.Errorf("ProjectDir = %q, want /work/proj", got)
	}
	if got := ev.SessionIdentifier(); got != "c-1" {
		t.Errorf("SessionIdentifier = %q, want c-1", got)
	}
	if got := ev.TaskText(); got != "rename a variable" {
		t.Errorf("TaskText = %q", got)
	}
	if ev.StepIdx == nil || *ev.StepIdx != 3 {
		t.Errorf("StepIdx = %v, want 3", ev.StepIdx)
	}
	if model, src := ev.ParentModelIdentifier(); model != "parent-model" || src != "payload" {
		t.Errorf("ParentModelIdentifier = (%q, %q), want (parent-model, payload)", model, src)
	}
	if got := ev.TranscriptRoot(); got != "/tmp" {
		t.Errorf("TranscriptRoot = %q, want /tmp", got)
	}
}

func TestEvent_TranscriptRootBrainLogs(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{
			name: "transcript.jsonl under brain conv logs",
			path: "/Users/me/.gemini/antigravity/brain/conv-123/.system_generated/logs/transcript.jsonl",
			want: "/Users/me/.gemini/antigravity/brain",
		},
		{
			name: "transcript_full.jsonl under brain conv logs",
			path: "/Users/me/.gemini/antigravity/brain/conv-123/.system_generated/logs/transcript_full.jsonl",
			want: "/Users/me/.gemini/antigravity/brain",
		},
		{
			name: "plain transcript path",
			path: "/var/logs/session.jsonl",
			want: "/var/logs",
		},
		{
			name: "empty path",
			path: "",
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := Event{TranscriptPath: tc.path}
			if got := ev.TranscriptRoot(); got != tc.want {
				t.Errorf("TranscriptRoot() = %q, want %q", got, tc.want)
			}
		})
	}
}
