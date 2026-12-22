// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A hook block left by an older setup is flagged: a wrong matcher, or a
// declared hook that shares event and command with another one.
func TestDoctor_StaleHookBlock(t *testing.T) {
	const named = `{"downshift-model-router":{"PreToolUse":[{"matcher":%q,"hooks":[{"type":"command","command":%q}]}]}}`
	const flat = `{"PreToolUse":[{"matcher":%q,"command":%q}]}`
	for _, tc := range []struct{ name, file, matcher, status, missing string }{
		{"shell hook missing", named, "invoke_subagent", doctorWarn, `matcher "run_command"`},
		{"wrong routing matcher", named, "run_command", doctorFail, `matcher "invoke_subagent"`},
		{"old flat shape is not wired", flat, "*", doctorFail, "0 of 3 expected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoctorFixture(t)
			writeFile(t, filepath.Join(f.home, ".gemini", "config", "hooks.json"),
				fmt.Sprintf(tc.file, tc.matcher, filepath.ToSlash(f.bin)+" antigravity"))
			f.env.Harness = "antigravity"
			c := f.check(t, buildDoctorReport(f.env), "antigravity", "hooks wired")
			wantStatus(t, c, tc.status)
			if !strings.Contains(c.Detail, tc.missing) || c.Fix != "downshift setup antigravity" {
				t.Errorf("detail %q fix %q", c.Detail, c.Fix)
			}
		})
	}
}

func TestDoctor_AntigravityFlatPreInvocationWired(t *testing.T) {
	f := newDoctorFixture(t)
	cmd := filepath.ToSlash(f.bin) + " antigravity"
	body, err := json.Marshal(map[string]any{
		"downshift-model-router": map[string]any{
			"PreToolUse": []any{
				map[string]any{"matcher": "invoke_subagent", "hooks": []any{map[string]any{"type": "command", "command": cmd}}},
				map[string]any{"matcher": "run_command", "hooks": []any{map[string]any{"type": "command", "command": cmd}}},
			},
			"PreInvocation": []any{
				map[string]any{"type": "command", "command": cmd},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(f.home, ".gemini", "config", "hooks.json"), string(body))
	f.env.Harness = "antigravity"
	c := f.check(t, buildDoctorReport(f.env), "antigravity", "hooks wired")
	wantStatus(t, c, doctorOK)
	if !strings.Contains(c.Detail, "3 of 3 expected") {
		t.Errorf("detail = %q, want 3 of 3 expected", c.Detail)
	}
}

func TestDoctor_AntigravityNestedPreInvocationRejected(t *testing.T) {
	f := newDoctorFixture(t)
	cmd := filepath.ToSlash(f.bin) + " antigravity"
	body, err := json.Marshal(map[string]any{
		"downshift-model-router": map[string]any{
			"PreToolUse": []any{
				map[string]any{"matcher": "invoke_subagent", "hooks": []any{map[string]any{"type": "command", "command": cmd}}},
				map[string]any{"matcher": "run_command", "hooks": []any{map[string]any{"type": "command", "command": cmd}}},
			},
			"PreInvocation": []any{
				map[string]any{"hooks": []any{map[string]any{"type": "command", "command": cmd}}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(f.home, ".gemini", "config", "hooks.json"), string(body))
	f.env.Harness = "antigravity"
	c := f.check(t, buildDoctorReport(f.env), "antigravity", "hooks wired")
	wantStatus(t, c, doctorWarn)
	if !strings.Contains(c.Detail, "2 of 3 expected") || !strings.Contains(c.Detail, "PreInvocation") {
		t.Errorf("detail = %q, want 2 of 3 expected missing PreInvocation", c.Detail)
	}
}
