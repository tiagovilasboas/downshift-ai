// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"reflect"
	"testing"
)

func TestReadOnly_SafeShapedForms(t *testing.T) {
	cases := []struct {
		name    string
		command string
		want    bool
	}{
		// Provably read-only shaped forms: unlocked.
		{"stderr merge", "git status 2>&1", true},
		{"stderr discard", "git status 2>/dev/null", true},
		{"stderr discard with space", "git status 2> /dev/null", true},
		{"pipe head", "git log --oneline | head -20", true},
		{"pipe tail", "git diff --stat | tail -10", true},
		{"pipe grep", "git log --oneline | grep fix", true},
		{"pipe rg", "git log --oneline | rg -i fix", true},
		{"pipe cat", "git diff | cat", true},
		{"pipe cat -n", "git log -n 5 | cat -n", true},
		{"pipe tr", "git status --short | tr 'a-z' 'A-Z'", true},
		{"pipe tr -d", "git branch | tr -d ' '", true},
		{"stderr merge and pipe", "git diff --stat 2>&1 | head -20", true},
		{"multi-stage read-only pipe", "git log --oneline | grep fix | sort -u | head -10", true},
		{"cd plain dir", "cd internal && git status", true},
		{"cd home relative", "cd ~/repo && git status --short", true},
		{"cd quoted dir", `cd "/safe/my repo" && git diff --stat 2>&1 | head -20`, true},
		{"quoted grep pattern", `grep -rn "func Decide" internal`, true},
		{"quoted find name", `find . -name "*.go" 2>/dev/null | head -20`, true},
		{"quoted sed range", `sed -n '10,20p' main.go`, true},
		{"quoted git log format", `git log -n 5 --format="%h %s"`, true},
		{"git rev suffix", "git show HEAD~1 --stat", true},
		{"safe last-segment glob ls", "ls -la internal/*.go", true},
		{"safe last-segment glob wc", "wc -l internal/*.go", true},
		{"safe last-segment glob grep", "grep -rn func internal/*.go | head -10", true},
		{"safe last-segment glob rg", "rg -n func internal/*.go", true},
		{"safe last-segment glob head", "head -n 20 internal/*.go", true},
		{"safe last-segment glob tail", "tail -20 internal/*.go", true},
		{"safe last-segment glob du", "du -sh internal/*", true},

		// Security rejections: MUST stay false.
		{"command subst", "git status $(id)", false},
		{"command subst in double quotes", `grep -rn "$(id)" internal`, false},
		{"command subst in single quotes", `grep -rn '$(id)' internal`, false},
		{"variable in double quotes", `grep -rn "$HOME" internal`, false},
		{"variable in single quotes", `grep -rn '$HOME' internal`, false},
		{"backtick", "git status `id`", false},
		{"backtick in single quotes", "grep -rn '`id`' internal", false},
		{"write redirect", "git status > out.txt", false},
		{"append redirect", "git status >> out.txt", false},
		{"stderr to file", "git status 2> err.txt", false},
		{"stdin redirect", "git status < in.txt", false},
		{"heredoc", "cat <<EOF", false},
		{"newline", "git status\nid", false},
		{"or true", "git status || true", false},
		{"or chain", "git status || rm -rf /", false},
		{"background", "git status &", false},
		{"semicolon chain", "cat /etc/passwd; rm -rf /", false},
		{"and chain of two read-only", "git status && git diff", false},
		{"and chain with rm -rf", "git status && rm -rf /", false},
		{"pipe to sh", "git status | sh", false},
		{"pipe to cat with file", "git status | cat /etc/passwd", false},
		{"pipe to tr with variable", `git status | tr "$HOME" x`, false},
		{"cd bare tilde", "cd ~ && git status", false},
		{"cd tilde traversal", "cd ~/../etc && git status", false},
		{"cd variable", "cd $HOME && git status", false},
		{"cd command subst", "cd $(pwd) && git status", false},
		{"env assignment", "GIT_EXTERNAL_DIFF=/tmp/x git diff 2>&1", false},
		{"quoted binary name", `'git' status`, false},
		{"find -exec", `find . -name "*.go" "-exec" "rm" "{}" ";"`, false},
		{"find --exec", "find . --exec rm", false},
		{"go test runner", "go test ./... 2>&1 | tail -20", false},
		{"mutating git commit", `git commit -m "msg" 2>&1`, false},
		{"mutating git push", "cd ~/repo && git push", false},
		{"mutating git diff output", `git diff --output="/tmp/x" | head`, false},
		{"mutating git grep pager", "git grep -O vim func", false},
		{"bare du star not read-only", "du -sh *", false},
		{"both 2>/dev/null and 2>&1", "git status 2>/dev/null 2>&1", false},
		{"double stderr merge", "git status 2>&1 2>&1", false},
		{"docker exec", "docker exec c1 ls 2>&1", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReadOnly(tc.command); got != tc.want {
				t.Fatalf("ReadOnly(%q) = %v, want %v", tc.command, got, tc.want)
			}
		})
	}
}

func TestDecide_SafeCdHomeAndQuoted(t *testing.T) {
	const w = "'" + exe + "' compact -- "
	accept := []struct {
		name, cmd, want, reason string
		segments                []string
	}{
		{
			name: "cd home-relative compound", cmd: "cd ~/Github/downshift-ai && go test ./...",
			want: "cd ~/Github/downshift-ai && " + w + "go test ./...", reason: ReasonAllowlistedCompound,
			segments: []string{"cd ~/Github/downshift-ai"},
		},
		{
			name: "cd home-relative with pipe", cmd: "cd ~/repo && git log --oneline | head -10",
			want: "cd ~/repo && " + w + "git log --oneline | head -10", reason: ReasonAllowlistedCompound,
			segments: []string{"cd ~/repo", "head -10"},
		},
		{
			name: "cd home-relative in 3-seg chain", cmd: "cd ~/repo && git status && go test ./...",
			want: "cd ~/repo && " + w + "git status && " + w + "go test ./...", reason: ReasonAllowlistedChain,
			segments: []string{"cd ~/repo", "go test ./..."},
		},
		{
			name: "cd double-quoted path", cmd: `cd "/Users/tiago/My Repo" && git status`,
			want: `cd "/Users/tiago/My Repo" && ` + w + "git status", reason: ReasonAllowlistedQuoted,
			segments: []string{`cd "/Users/tiago/My Repo"`, "cd /Users/tiago/My Repo"},
		},
		{
			name: "cd single-quoted path in chain", cmd: `cd '/safe/path' && git status && go test ./...`,
			want: `cd '/safe/path' && ` + w + "git status && " + w + "go test ./...", reason: ReasonAllowlistedQuoted,
			segments: []string{`cd '/safe/path'`, "cd /safe/path", "go test ./..."},
		},
	}
	for _, tc := range accept {
		t.Run(tc.name, func(t *testing.T) {
			d := Decide(tc.cmd, exe)
			if !d.Rewrite || d.Command != tc.want || d.Reason != tc.reason || !reflect.DeepEqual(d.Segments, tc.segments) {
				t.Fatalf("Decide(%q) = %+v\nwant command=%q reason=%s segments=%q", tc.cmd, d, tc.want, tc.reason, tc.segments)
			}
		})
	}
	refuse := []string{
		"cd ~ && go test ./...",
		"cd ~/ && go test ./...",
		"cd ~root/repo && go test ./...",
		"cd ~/../etc && go test ./...",
		"cd ~/a/../../etc && go test ./...",
		"cd ~/$HOME && go test ./...",
		"cd ~/$(id) && go test ./...",
		"cd ~/*.go && go test ./...",
		`cd "$HOME/repo" && go test ./...`,
		`cd "$(pwd)" && go test ./...`,
		`cd '$HOME' && go test ./...`,
		"cd 'a\nb' && go test ./...",
		`cd "a\nb" && go test ./...`,
		`cd "-P" && go test ./...`,
		`cd "" && go test ./...`,
		`cd "/safe/path" && rm -rf /`,
	}
	for _, cmd := range refuse {
		t.Run("refuse/"+cmd, func(t *testing.T) {
			if d := Decide(cmd, exe); d.Rewrite {
				t.Fatalf("Decide(%q) rewrote unexpectedly: %+v", cmd, d)
			}
		})
	}
}
