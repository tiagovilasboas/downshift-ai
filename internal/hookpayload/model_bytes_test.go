// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package hookpayload

import "testing"

func TestModelFieldBytes(t *testing.T) {
	cases := []struct {
		name   string
		stdout string
		fields []string
		want   int
	}{
		{"nested additionalContext", `{"hookSpecificOutput":{"hookEventName":"PreToolUse","additionalContext":"abcde"}}` + "\n", []string{"additionalContext"}, 5},
		{"systemMessage is not named", `{"systemMessage":"downshift: x","hookSpecificOutput":{"updatedInput":{"model":"haiku"}}}`, []string{"additionalContext"}, 0},
		{"top-level agent_message", `{"permission":"allow","agent_message":"downshift: abc"}`, []string{"agent_message"}, 14},
		{"decoded length, not escaped", `{"agent_message":"a\nb\"c"}`, []string{"agent_message"}, 5},
		{"two JSON values", "{\"agent_message\":\"ab\"}\n{\"agent_message\":\"cd\"}\n", []string{"agent_message"}, 4},
		{"inside an array", `{"x":[{"agent_message":"abc"}]}`, []string{"agent_message"}, 3},
		{"non-string value ignored", `{"agent_message":{"agent_message":"ab"}}`, []string{"agent_message"}, 2},
		{"no fields declared", `{"agent_message":"abc"}`, nil, 0},
		{"not JSON", "downshift: plain text", []string{"agent_message"}, 0},
		{"empty", "", []string{"agent_message"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ModelFieldBytes([]byte(tc.stdout), tc.fields); got != tc.want {
				t.Errorf("ModelFieldBytes = %d, want %d", got, tc.want)
			}
		})
	}
}
