// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity_test

import (
	"encoding/json"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/antigravity"
)

func TestIsPreInvocation(t *testing.T) {
	if !antigravity.IsPreInvocation(antigravity.Event{HookEventName: "PreInvocation"}) {
		t.Fatal("expected IsPreInvocation=true for hookEventName=PreInvocation")
	}
	for _, name := range []string{"", "PreToolUse", "PostToolUse"} {
		if antigravity.IsPreInvocation(antigravity.Event{HookEventName: name}) {
			t.Errorf("expected IsPreInvocation=false for %q", name)
		}
	}
}

func TestPreInvocationWithNote_WireSchema(t *testing.T) {
	emptyBytes, err := json.Marshal(antigravity.PreInvocationWithNote(""))
	if err != nil {
		t.Fatalf("marshal empty: %v", err)
	}
	if string(emptyBytes) != "{}" {
		t.Fatalf("empty note marshaled to %s, want {}", emptyBytes)
	}

	const wantNote = "downshift: this session's context is ~210k tokens."
	notedBytes, err := json.Marshal(antigravity.PreInvocationWithNote(wantNote))
	if err != nil {
		t.Fatalf("marshal noted: %v", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(notedBytes, &raw); err != nil {
		t.Fatalf("unmarshal noted: %v", err)
	}
	if len(raw) != 1 {
		t.Fatalf("top-level keys = %v, want only injectSteps", raw)
	}
	steps, ok := raw["injectSteps"].([]any)
	if !ok || len(steps) != 1 {
		t.Fatalf("injectSteps = %T %v, want 1-element array", raw["injectSteps"], raw["injectSteps"])
	}
	step, ok := steps[0].(map[string]any)
	if !ok || len(step) != 1 {
		t.Fatalf("step = %v, want only systemMessage object", steps[0])
	}
	msgObj, ok := step["systemMessage"].(map[string]any)
	if !ok || len(msgObj) != 1 || msgObj["systemMessage"] != wantNote {
		t.Fatalf("systemMessage = %T %v, want nested {systemMessage:%q}", step["systemMessage"], step["systemMessage"], wantNote)
	}
}

func TestPreInvocationPayloadDecode(t *testing.T) {
	raw := []byte(`{
		"hookEventName": "PreInvocation",
		"invocationNum": 3,
		"conversationId": "conv-abc",
		"transcriptPath": "/tmp/conv-abc/.system_generated/logs/transcript.jsonl",
		"modelName": "gemini-4-hydrogen"
	}`)
	var ev antigravity.Event
	if err := json.Unmarshal(raw, &ev); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !antigravity.IsPreInvocation(ev) {
		t.Fatal("expected IsPreInvocation=true")
	}
	if ev.InvocationNum != 3 {
		t.Errorf("InvocationNum = %d, want 3", ev.InvocationNum)
	}
	if ev.SessionIdentifier() != "conv-abc" {
		t.Errorf("SessionIdentifier = %q, want conv-abc", ev.SessionIdentifier())
	}
	if m, src := ev.ParentModelIdentifier(); m != "gemini-4-hydrogen" || src != "payload" {
		t.Errorf("ParentModelIdentifier = (%q, %q)", m, src)
	}
}
