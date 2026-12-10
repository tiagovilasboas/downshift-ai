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
		warn     bool
		want     []string
		notWant  []string
	}{
		{"listed", 10, nil, true, []string{"2 built-in tools loaded but never called in 10 sessions (30 days)", "tokens per turn", "NotebookEdit, WebFetch", "cache reads, not billable", "tools-deny-study-2026-12-09"}, []string{"mcp__", "Bash,"}},
		{"called only in a subagent", 10, []string{"WebFetch"}, true, []string{"1 built-in tools", "NotebookEdit"}, []string{"WebFetch"}},
		{"too few sessions", 9, nil, false, []string{"fewer than 10"}, []string{"NotebookEdit", "deny-unused"}},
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
			wantStatus, wantFix := doctorOK, false
			if tc.warn {
				wantStatus, wantFix = doctorWarn, true
			}
			if !ok || row.Status != wantStatus || (row.Fix != "") != wantFix || row.Harness != "claude-code" {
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

func TestUnusedToolsRowAllDenied(t *testing.T) {
	home := t.TempDir()
	t.Chdir(t.TempDir())
	dir := filepath.Join(home, ".claude", "projects", "p")
	for i := 0; i < 10; i++ {
		writeToolSession(t, filepath.Join(dir, fmt.Sprintf("s%d.jsonl", i)), []string{"Bash"})
	}
	if err := os.WriteFile(filepath.Join(home, ".claude", "settings.json"),
		[]byte(`{"permissions":{"deny":["NotebookEdit","WebFetch"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	row, ok := unusedRow(t, home)
	if !ok || row.Status != doctorOK || row.Fix != "" || !strings.Contains(row.Detail, "already denied") {
		t.Fatalf("row = %+v ok=%v", row, ok)
	}
	if err := os.WriteFile(filepath.Join(home, ".claude", "settings.json"),
		[]byte(`{"permissions":{"deny":["NotebookEdit"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	row, _ = unusedRow(t, home)
	if row.Status != doctorWarn || row.Fix == "" || strings.Contains(row.Detail, "NotebookEdit") || !strings.Contains(row.Detail, "WebFetch") {
		t.Fatalf("row = %+v", row)
	}
}
