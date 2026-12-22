// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import "github.com/tiagovilasboas/downshift-ai/internal/core"

// PreInvocationOutput is the strict PreInvocationHookResult wire payload for
// Antigravity. Unknown top-level keys are rejected by the harness, so only
// injectSteps (omitted when empty) is serialized.
type PreInvocationOutput struct {
	InjectSteps []InjectStep `json:"injectSteps,omitempty"`
}

// InjectStep wraps one synthetic message step injected before the model call.
type InjectStep struct {
	SystemMessage *SystemMessagePayload `json:"systemMessage,omitempty"`
}

// SystemMessagePayload carries the text of an injected system message step.
type SystemMessagePayload struct {
	SystemMessage string `json:"systemMessage"`
}

// PreInvocationWithNote returns the PreInvocationHookResult carrying note, or
// the empty struct (marshaling to {}) when note is empty.
func PreInvocationWithNote(note string) PreInvocationOutput {
	if note == "" {
		return PreInvocationOutput{}
	}
	return PreInvocationOutput{
		InjectSteps: []InjectStep{{
			SystemMessage: &SystemMessagePayload{SystemMessage: note},
		}},
	}
}

// IsPreInvocation reports whether ev is an Antigravity PreInvocation hook event.
func IsPreInvocation(ev Event) bool {
	return ev.HookEventName == core.AntigravityCaps.ContextNoteEvent
}
