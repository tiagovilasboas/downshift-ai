// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package shellwrap

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Unprompted modes (e.g. Claude Code auto/bypassPermissions) and approving or
// unknown-rules harnesses (Codex, Cursor) rewrite provably read-only shaped
// commands while keeping mutating commands, runners, chains, and unsafe forms
// fail-closed.
func TestHandleUnprompted_SafeReadOnlyShapes(t *testing.T) {
	plain := rewritingHarness(t, false, false) // claude-code
	cases := []struct {
		name    string
		command string
		rewrite bool
		skip    string
	}{
		{"git status 2>&1", "git status 2>&1", true, ""},
		{"git log piped to head", "git log --oneline | head -20", true, ""},
		{"git diff piped to grep and tail", "git diff | grep func | tail -10", true, ""},
		{"git diff piped to cat", "git diff | cat", true, ""},
		{"git status piped to tr", "git status --short | tr 'a-z' 'A-Z'", true, ""},
		{"cd home-relative then git status", "cd ~/repo && git status", true, ""},
		{"cd quoted then git log", `cd "/safe/path" && git log -n 5`, true, ""},
		{"quoted grep", `grep -rn "func Decide" internal`, true, ""},
		{"quoted find with 2>/dev/null", `find . -name "*.go" 2>/dev/null | head -20`, true, ""},
		{"safe glob ls", "ls -la internal/*.go", true, ""},
		{"safe glob wc", "wc -l internal/*.go", true, ""},
		{"go test stays not_read_only", "go test ./... 2>&1 | tail -20", false, ReasonNotReadOnly},
		{"git commit stays not_read_only", `git commit -m "msg"`, false, ReasonNotReadOnly},
		{"cd then git push stays not_read_only", "cd ~/repo && git push", false, ReasonNotReadOnly},
		{"or true stays not_read_only", "git status || true", false, ReasonNotReadOnly},
		{"chain stays not_read_only", "git status && git diff", false, ReasonNotReadOnly},
		{"echo banner chain stays not_read_only", `echo "=== test ===" && git status`, false, ReasonNotReadOnly},
		{"du bare star stays not_read_only", "du -sh *", false, ReasonNotReadOnly},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withEnv(t, true, nil, true)
			ev := shapedShell{fakeShell: fakeShell{command: tc.command}, unprompted: true}
			r := Handle(plain, ev, "")
			if (r.Rewrite != nil) != tc.rewrite || r.Skip != tc.skip {
				t.Fatalf("Handle(%q) rewrite=%v skip=%q, want rewrite=%v skip=%q",
					tc.command, r.Rewrite != nil, r.Skip, tc.rewrite, tc.skip)
			}
		})
	}
}

// A quoted deny/ask rule on cd or echo still stops a rewrite that uses quoted
// cd or quoted echo, while an unrelated quoted rule does not.
func TestQuotedRules_ApplyToQuotedCdAndEcho(t *testing.T) {
	cases := []struct {
		name        string
		command     string
		rules       []string
		wantRewrite bool
		wantSkip    string
	}{
		{
			name:        "exact cd rule denies quoted cd segment",
			command:     `cd "/safe/path" && git status`,
			rules:       []string{`Bash(cd "/safe/path")`},
			wantRewrite: false,
			wantSkip:    execwrap.SkipDenied,
		},
		{
			name:        "quoted cd rule blocks quoted cd via quoted_rule",
			command:     `cd "/safe/path" && git status`,
			rules:       []string{`Bash(cd "/other/secret")`},
			wantRewrite: false,
			wantSkip:    ReasonQuotedRule,
		},
		{
			name:        "unrelated quoted rule allows quoted cd",
			command:     `cd "/safe/path" && git status`,
			rules:       []string{`Bash(curl -d "x" *)`},
			wantRewrite: true,
		},
		{
			name:        "quoted echo rule blocks quoted echo chain",
			command:     `echo "=== test ===" && go test ./...`,
			rules:       []string{`Bash(echo "secret")`},
			wantRewrite: false,
			wantSkip:    ReasonQuotedRule,
		},
		{
			name:        "unrelated quoted rule allows quoted echo chain",
			command:     `echo "=== test ===" && go test ./...`,
			rules:       []string{`Bash(git commit -m "wip")`},
			wantRewrite: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withEnv(t, true, nil, true)
			r := Handle("claude-code", ruledShell{command: tc.command, rules: tc.rules}, "")
			if (r.Rewrite != nil) != tc.wantRewrite || r.Skip != tc.wantSkip {
				t.Fatalf("Handle(%q, %v) = rewrite=%v skip=%q, want rewrite=%v skip=%q",
					tc.command, tc.rules, r.Rewrite != nil, r.Skip, tc.wantRewrite, tc.wantSkip)
			}
		})
	}
}
