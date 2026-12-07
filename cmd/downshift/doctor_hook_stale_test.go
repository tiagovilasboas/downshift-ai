// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A hook block left by an older setup is flagged: a wrong matcher, or a
// declared hook that shares event and command with another one.
func TestDoctor_StaleHookBlock(t *testing.T) {
	for _, tc := range []struct{ name, matcher, status, missing string }{
		{"shell hook missing", "invoke_subagent", doctorWarn, `matcher "run_command"`},
		{"wrong routing matcher", "run_command", doctorFail, `matcher "invoke_subagent"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoctorFixture(t)
			writeFile(t, filepath.Join(f.home, ".gemini", "config", "hooks.json"),
				fmt.Sprintf(`{"PreToolUse":[{"matcher":%q,"command":%q}]}`, tc.matcher, filepath.ToSlash(f.bin)+" antigravity"))
			f.env.Harness = "antigravity"
			c := f.check(t, buildDoctorReport(f.env), "antigravity", "hooks wired")
			wantStatus(t, c, tc.status)
			if !strings.Contains(c.Detail, tc.missing) || c.Fix != "downshift setup antigravity" {
				t.Errorf("detail %q fix %q", c.Detail, c.Fix)
			}
		})
	}
}

func TestMatcherCovers(t *testing.T) {
	for _, c := range []struct {
		have, want string
		ok         bool
	}{
		{"", "Bash", true}, {"*", "Bash", true}, {"Agent|Task|Other", "Agent|Task", true},
		{"Task", "Agent|Task", false}, {"WebFetch", "WebFetch|mcp__.*", false},
		{"*spawn_run*", "*spawn_run*", true}, {"x", "", true},
	} {
		if got := matcherCovers(c.have, c.want); got != c.ok {
			t.Errorf("matcherCovers(%q, %q) = %v", c.have, c.want, got)
		}
	}
}
