// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

// writeToolSession writes one Claude Code log whose shape lists tools and whose
// assistant turns call the named tools.
func writeToolSession(t *testing.T, path string, calls []string) {
	t.Helper()
	tool := func(n string) string { return fmt.Sprintf(`{"name":%q,"description":%q}`, n, strings.Repeat("d", 200)) }
	lines := []string{
		`{"type":"api-request-shape","shapeHash":"h","shape":{"system":[{"text":"` + strings.Repeat("s", 400) + `"}],"tools":[` +
			strings.Join([]string{tool("Bash"), tool("NotebookEdit"), tool("WebFetch"), tool("mcp__s__t")}, ",") + `]}}`,
		`{"type":"api-request","shapeHash":"h"}`,
	}
	for i, c := range calls {
		lines = append(lines, fmt.Sprintf(`{"type":"assistant","message":{"id":"c%d","content":[{"type":"tool_use","name":%q,"input":{}}],"usage":{"input_tokens":500}}}`, i, c))
	}
	if len(calls) == 0 {
		lines = append(lines, `{"type":"assistant","message":{"id":"c0","usage":{"input_tokens":500}}}`)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func unusedRow(t *testing.T, home string) (doctorCheck, bool) {
	t.Helper()
	rep := &doctorReport{}
	checkUnusedTools(rep, doctorEnv{Home: home})
	for _, c := range rep.Checks {
		if c.ID == "unused-tools" {
			return c, true
		}
	}
	return doctorCheck{}, false
}

func TestUnusedToolsRow(t *testing.T) {
	tests := []struct {
		name     string
		sessions int
		subCalls []string
		want     []string
		notWant  []string
	}{
		{"listed", 10, nil, []string{"2 built-in tools loaded but never called in 10 sessions (30 days)", "tokens per turn", "NotebookEdit, WebFetch", "downshift tools deny-unused --dry-run"}, []string{"mcp__", "Bash,"}},
		{"called only in a subagent", 10, []string{"WebFetch"}, []string{"1 built-in tools", "NotebookEdit"}, []string{"WebFetch"}},
		{"too few sessions", 9, nil, []string{"fewer than 10"}, []string{"NotebookEdit", "deny-unused"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			dir := filepath.Join(home, ".claude", "projects", "p")
			for i := 0; i < tc.sessions; i++ {
				writeToolSession(t, filepath.Join(dir, fmt.Sprintf("s%d.jsonl", i)), []string{"Bash"})
			}
			if tc.subCalls != nil {
				writeToolSession(t, filepath.Join(dir, "s0", "subagents", "agent-1.jsonl"), tc.subCalls)
			}
			row, ok := unusedRow(t, home)
			if !ok || row.Status != doctorOK || row.Fix != "" || row.Harness != "claude-code" {
				t.Fatalf("row = %+v ok=%v", row, ok)
			}
			for _, w := range tc.want {
				if !strings.Contains(row.Detail, w) {
					t.Errorf("detail %q lacks %q", row.Detail, w)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(row.Detail, w) {
					t.Errorf("detail %q has %q", row.Detail, w)
				}
			}
			raw, _ := json.Marshal(row)
			if !strings.Contains(string(raw), `"id":"unused-tools"`) {
				t.Errorf("json = %s", raw)
			}
		})
	}
}

func TestUnusedToolsText(t *testing.T) {
	cands := []fixedcontext.Candidate{{Name: "A", Chars: 60000}, {Name: "B", Chars: 15000}}
	if got := unusedToolsText(cands, 20, 4); !strings.Contains(got, "2 built-in tools loaded but never called in 20 sessions (30 days): ≈18.8k tokens per turn. A, B") {
		t.Fatalf("calibrated: %q", got)
	}
	if got := unusedToolsText(cands, 20, 0); !strings.Contains(got, "75000 characters per turn") {
		t.Fatalf("uncalibrated: %q", got)
	}
}

func TestUnusedToolsNoRowWithoutHome(t *testing.T) {
	if _, ok := unusedRow(t, ""); ok {
		t.Fatal("row without HOME")
	}
}
