// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func seedUnusedSessions(t *testing.T, home string, n int) {
	t.Helper()
	dir := filepath.Join(home, ".claude", "projects", "p")
	for i := 0; i < n; i++ {
		writeToolSession(t, filepath.Join(dir, fmt.Sprintf("s%d.jsonl", i)), []string{"Bash"})
	}
}

// The row judges from every session, so its fix must name --scope user, and a
// tool denied in the user settings must not be reported again.
func TestUnusedToolsFixAndUserScopeDeny(t *testing.T) {
	tests := []struct {
		name      string
		userDeny  string
		warn      bool
		wantFix   []string
		wantText  []string
		notInText []string
	}{
		{"fix names user scope", "", true,
			[]string{"deny-unused --scope user --dry-run", "deny-unused --scope user --yes", "~/.claude/settings.json", "nothing is written without a yes"},
			[]string{"NotebookEdit, WebFetch"}, nil},
		{"one tool denied at user scope", `{"permissions":{"deny":["WebFetch"]}}`, true,
			[]string{"--scope user"}, []string{"1 built-in tools"}, []string{"WebFetch"}},
		{"all denied at user scope", `{"permissions":{"deny":["WebFetch","NotebookEdit"]}}`, false,
			nil, []string{"already denied"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			home := t.TempDir()
			seedUnusedSessions(t, home, 10)
			if tc.userDeny != "" {
				if err := os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(tc.userDeny), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			row, ok := unusedRow(t, home)
			if !ok || (row.Status == doctorWarn) != tc.warn {
				t.Fatalf("row = %+v ok=%v", row, ok)
			}
			for _, w := range tc.wantFix {
				if !strings.Contains(row.Fix, w) {
					t.Errorf("fix %q lacks %q", row.Fix, w)
				}
			}
			if strings.Contains(row.Fix, "deny-unused --dry-run") {
				t.Errorf("fix has the local-scope form: %q", row.Fix)
			}
			for _, w := range tc.wantText {
				if !strings.Contains(row.Detail, w) {
					t.Errorf("detail %q lacks %q", row.Detail, w)
				}
			}
			for _, w := range tc.notInText {
				if strings.Contains(row.Detail, w) {
					t.Errorf("detail %q has %q", row.Detail, w)
				}
			}
		})
	}
}

// A read cut short by the time budget is not a complete finding: no tool list,
// no warning, no fix, and the row says how much was read.
func TestUnusedToolsTruncatedRead(t *testing.T) {
	old := fixedContextBudget
	t.Cleanup(func() { fixedContextBudget = old })
	tests := []struct {
		name   string
		budget time.Duration
		want   []string
		warn   bool
	}{
		{"budget spent", -time.Second, []string{"read ", " of up to 100 sessions", "partial read", "no tool is judged unused"}, false},
		{"full read", 3 * time.Second, []string{"NotebookEdit, WebFetch"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			fixedContextBudget = tc.budget
			home := t.TempDir()
			seedUnusedSessions(t, home, 12)
			row, ok := unusedRow(t, home)
			if !ok || (row.Status == doctorWarn) != tc.warn || (row.Fix != "") != tc.warn {
				t.Fatalf("row = %+v ok=%v", row, ok)
			}
			for _, w := range tc.want {
				if !strings.Contains(row.Detail, w) {
					t.Errorf("detail %q lacks %q", row.Detail, w)
				}
			}
			if !tc.warn && strings.Contains(row.Detail, "NotebookEdit") {
				t.Errorf("partial read lists tools: %q", row.Detail)
			}
		})
	}
}
