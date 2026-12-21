// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

// WithNote is this PreToolUse answer with note added to the text the model
// reads (additionalContext). Wire only: the shared hook runner decides whether
// a note is due. An existing note stays first; the decision, the updated input
// and the system message are kept as they are.
func (o Output) WithNote(note string) any {
	if note == "" {
		return o
	}
	h := HookSpecificOutput{}
	if o.HookSpecificOutput != nil {
		h = *o.HookSpecificOutput
	}
	if h.HookEventName == "" {
		h.HookEventName = "PreToolUse"
	}
	if h.AdditionalContext != "" {
		h.AdditionalContext += "\n" + note
	} else {
		h.AdditionalContext = note
	}
	o.HookSpecificOutput = &h
	return o
}
