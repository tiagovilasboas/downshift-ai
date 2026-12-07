// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"slices"
	"testing"
)

func TestMatcherCovers(t *testing.T) {
	for _, c := range []struct {
		have, want string
		ok         bool
	}{
		{"", "Bash", true}, {"*", "Bash", true}, {"Agent|Task|Other", "Agent|Task", true},
		{"Task", "Agent|Task", false}, {"WebFetch", "WebFetch|mcp__.*", false},
		{"*spawn_run*", "*spawn_run*", true}, {"x", "", true},
	} {
		if got := MatcherCovers(c.have, c.want); got != c.ok {
			t.Errorf("MatcherCovers(%q, %q) = %v", c.have, c.want, got)
		}
	}
}

// A stale block keeps a matcher that already covers a hook and gets only what
// is missing, in the place that holds it, with no second routing hook.
func TestSetupCompletesStaleHookBlock(t *testing.T) {
	const old = `{"matcher":"invoke_subagent|spawn_agent","command":"/old/downshift antigravity"}`
	for _, tc := range []struct {
		name, file string
		group      string // hook name holding the event list afterwards
		matchers   []string
	}{
		{"named group", `{"mine":{"PreToolUse":[` + old + `]}}`, "mine", []string{"invoke_subagent|spawn_agent", "run_command"}},
		{"top level", `{"PreToolUse":[` + old + `]}`, "downshift-model-router", []string{"invoke_subagent|spawn_agent", "run_command"}},
		{"named group, exact matcher", `{"mine":{"PreToolUse":[{"matcher":"invoke_subagent","command":"/old/downshift antigravity"}]}}`,
			"mine", []string{"invoke_subagent", "run_command"}},
		{"only the shell hook covered", `{"PreToolUse":[{"matcher":"run_command|x","command":"/old/downshift antigravity"}]}`,
			"downshift-model-router", []string{"run_command|x", "invoke_subagent"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newSetupEnv(t, ".gemini")
			e.write(".gemini/config/hooks.json", tc.file)
			for range 2 { // the second run changes nothing
				if code, out, errOut := e.run("--yes", "antigravity"); code != 0 {
					t.Fatalf("exit %d\n%s%s", code, out, errOut)
				}
			}
			doc := parseDoc(t, e.read(".gemini/config/hooks.json"))
			if len(doc) != 1 {
				t.Fatalf("an entry landed outside the group: %v", doc)
			}
			var got []string
			for _, item := range doc[tc.group].(map[string]any)["PreToolUse"].([]any) {
				entry := item.(map[string]any)
				got = append(got, entry["matcher"].(string))
				h := entry["hooks"].([]any)[0].(map[string]any)
				if h["command"] != testBin+" antigravity" {
					t.Errorf("command %v", h["command"])
				}
			}
			if !slices.Equal(got, tc.matchers) {
				t.Errorf("matchers %q, want %q", got, tc.matchers)
			}
		})
	}
}
