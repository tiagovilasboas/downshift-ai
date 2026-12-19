// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"reflect"
	"strings"
	"testing"
)

func TestDecide_ExtendedSafeGlobs(t *testing.T) {
	const w = "'" + exe + "' compact -- "
	accept := []struct {
		name, cmd, want string
		family          Family
	}{
		{"ls glob", "ls -la internal/*.go", w + "ls -la internal/*.go", FamilyLs},
		{"ls glob with pipe head", "ls -la internal/*.go | head -20", w + "ls -la internal/*.go | head -20", FamilyLs},
		{"grep glob path", "grep -rn func internal/*.go", w + "grep -rn func internal/*.go", FamilyGrep},
		{"grep -e glob path", "grep -rn -e func internal/*.go", w + "grep -rn -e func internal/*.go", FamilyGrep},
		{"grep glob with cd and pipe", "cd ~/repo && grep -rn func internal/*.go | head -10", "cd ~/repo && " + w + "grep -rn func internal/*.go | head -10", FamilyGrep},
		{"rg glob path", "rg -n func internal/*.go", w + "rg -n func internal/*.go", FamilyRg},
		{"rg --files glob", "rg --files internal/a*", w + "rg --files internal/a*", FamilyRgFiles},
		{"head glob", "head -n 20 internal/*.go", w + "head -n 20 internal/*.go", FamilyFileRead},
		{"tail glob", "tail -20 internal/a?.go", w + "tail -20 internal/a?.go", FamilyFileRead},
		{"wc glob in compound cd", "cd internal && wc -l pkg/*.go", "cd internal && " + w + "wc -l pkg/*.go", FamilyWc},
		{"glob in chain segment", "git status && ls -la internal/*.go", w + "git status && " + w + "ls -la internal/*.go", FamilyGitStatus},
		{"glob compound in chain", "git status && grep -rn func internal/*.go | head -5", w + "git status && " + w + "grep -rn func internal/*.go | head -5", FamilyGitStatus},
		{"git status glob", "git status internal/*.go", w + "git status internal/*.go", FamilyGitStatus},
		{"git status -s glob", "git status -s internal/*.go", w + "git status -s internal/*.go", FamilyGitStatus},
		{"git diff glob", "git diff internal/*.go", w + "git diff internal/*.go", FamilyGitDiff},
		{"git diff --stat -- glob", "git diff --stat -- internal/*.go", w + "git diff --stat -- internal/*.go", FamilyGitDiff},
		{"git -C repo diff glob", "git -C repo diff internal/*.go", w + "git -C repo diff internal/*.go", FamilyGitDiff},
		{"git log -- glob", "git log -n 5 -- internal/*.go", w + "git log -n 5 -- internal/*.go", FamilyGitLog},
		{"git show -- glob", "git show HEAD -- internal/*.go", w + "git show HEAD -- internal/*.go", FamilyGitShow},
		{"git ls-files -m glob", "git ls-files -m internal/*.go", w + "git ls-files -m internal/*.go", FamilyGitLsFiles},
		{"git grep glob", "git grep -n foo internal/*.go", w + "git grep -n foo internal/*.go", FamilyGitGrep},
	}
	for _, tc := range accept {
		t.Run(tc.name, func(t *testing.T) {
			d := Decide(tc.cmd, exe)
			if !d.Rewrite || d.Command != tc.want || d.Family != tc.family {
				t.Fatalf("Decide(%q) = %+v, want command=%q family=%s", tc.cmd, d, tc.want, tc.family)
			}
		})
	}
	refuse := []string{
		"ls *",
		"ls *.go",
		"ls -la *.go",
		"ls /etc/*",
		"ls internal/*/a.go",
		"ls ../../dev/z*",
		"ls [ab].go",
		"ls {a,b}.go",
		"ls ~/a*.go",
		"grep -rn foo* .",
		"grep -rn -e foo* internal/a.go",
		"rg -n foo* internal",
		"rg -n --pre cat foo internal/*.go",
		"head -n 20 *.go",
		"head -n 1* internal/a.go",
		"tail -f internal/*.go",
		"tail -20 /proc/s*",
		"cat internal/*.go",
		"rm -rf internal/*.go",
		"git add internal/*.go",
		"git log -n 5 internal/*.go",
		"git show HEAD internal/*.go",
		"git -C repo* diff internal/a.go",
		"git diff --output=out.txt internal/*.go",
		"git diff -G foo* internal/a.go",
		"git grep -n foo* internal/a.go",
	}
	for _, cmd := range refuse {
		t.Run("refuse/"+cmd, func(t *testing.T) {
			if d := Decide(cmd, exe); d.Rewrite {
				t.Fatalf("Decide(%q) rewrote unexpectedly: %+v", cmd, d)
			}
		})
	}
	roCases := []struct {
		cmd  string
		want bool
	}{
		{"git diff internal/*.go", true},
		{"git log -n 5 -- internal/*.go", true},
		{"git add internal/*.go", false},
	}
	for _, tc := range roCases {
		t.Run("readonly/"+tc.cmd, func(t *testing.T) {
			if got := ReadOnly(tc.cmd); got != tc.want {
				t.Fatalf("ReadOnly(%q) = %v, want %v", tc.cmd, got, tc.want)
			}
		})
	}
}

func TestDecide_SafeQuotedKeptChainSegments(t *testing.T) {
	const w = "'" + exe + "' compact -- "
	accept := []struct {
		name, cmd, want string
		segments        []string
	}{
		{
			name: "echo double-quoted banner", cmd: `echo "=== test ===" && go test ./...`,
			want:     `echo "=== test ===" && ` + w + "go test ./...",
			segments: []string{`echo "=== test ==="`, "echo === test ==="},
		},
		{
			name: "echo single-quoted banner", cmd: `echo '--- step 1 ---' && git status`,
			want:     `echo '--- step 1 ---' && ` + w + "git status",
			segments: []string{`echo '--- step 1 ---'`, "echo --- step 1 ---"},
		},
		{
			name: "echo -n quoted", cmd: `echo -n "running: " && go vet ./...`,
			want:     `echo -n "running: " && ` + w + "go vet ./...",
			segments: []string{`echo -n "running: "`, "echo -n running: "},
		},
		{
			name: "printf safe format", cmd: `printf "section: %s" "tests" && go test ./...`,
			want:     `printf "section: %s" "tests" && ` + w + "go test ./...",
			segments: []string{`printf "section: %s" "tests"`, "printf section: %s tests"},
		},
		{
			name: "echo with apostrophe in double quotes", cmd: `echo "don't fail" && go test ./...`,
			want:     `echo "don't fail" && ` + w + "go test ./...",
			segments: []string{`echo "don't fail"`, "echo don't fail"},
		},
	}
	for _, tc := range accept {
		t.Run(tc.name, func(t *testing.T) {
			d := Decide(tc.cmd, exe)
			if !d.Rewrite || d.Command != tc.want || d.Reason != ReasonAllowlistedQuoted || !reflect.DeepEqual(d.Segments, tc.segments) {
				t.Fatalf("Decide(%q) = %+v\nwant command=%q reason=%s segments=%q", tc.cmd, d, tc.want, ReasonAllowlistedQuoted, tc.segments)
			}
		})
	}
	// WithSession/WithHarness must still tag the wrapped command even when a
	// double-quoted kept segment holds an apostrophe.
	d := Decide(`echo "don't fail" && go test ./...`, exe)
	tagged := WithSession(d.Command, hashA)
	if !strings.Contains(tagged, " compact --session="+hashA+" -- go test ./...") {
		t.Fatalf("WithSession failed after apostrophe in double quotes: %s", tagged)
	}
	// A kept echo holding "'foo' compact --" must not be tagged.
	d2 := Decide(`echo 'foo' compact -- bar && go test ./...`, exe)
	tagged2 := WithSession(d2.Command, hashA)
	if strings.Count(tagged2, " compact --session="+hashA+" --") != 1 || !strings.HasPrefix(tagged2, "echo 'foo' compact -- bar && ") {
		t.Fatalf("WithSession corrupted kept echo segment: %s", tagged2)
	}

	refuse := []string{
		`echo "$HOME" && go test ./...`,
		`echo '$HOME' && go test ./...`,
		`echo "$(id)" && go test ./...`,
		`echo '$(id)' && go test ./...`,
		"echo \"`id`\" && go test ./...",
		"echo '`id`' && go test ./...",
		`echo "a\nb" && go test ./...`,
		`echo 'a\nb' && go test ./...`,
		"echo 'a\nb' && go test ./...",
		`echo -e "hi" && go test ./...`,
		`echo -ne "hi" && go test ./...`,
		`printf -v PATH "/tmp/evil" && go test ./...`,
		`printf -- "%s" "x" && go test ./...`,
		`echo "rm -rf /" && go test ./...`,
		`echo "hi" > out.txt && go test ./...`,
		`sh -c "echo hi" && go test ./...`,
		`python -c "print(1)" && go test ./...`,
		`echo "a" && echo "b"`,
	}
	for _, cmd := range refuse {
		t.Run("refuse/"+cmd, func(t *testing.T) {
			if d := Decide(cmd, exe); d.Rewrite {
				t.Fatalf("Decide(%q) rewrote unexpectedly: %+v", cmd, d)
			}
		})
	}
}

func TestDecide_CatAndTrPipeFilters(t *testing.T) {
	const w = "'" + exe + "' compact -- "
	accept := []struct {
		name, cmd, want, reason string
	}{
		{"pipe cat bare", "git diff | cat", w + "git diff | cat", ReasonAllowlistedCompound},
		{"pipe cat -n", "git log -n 5 | cat -n", w + "git log -n 5 | cat -n", ReasonAllowlistedCompound},
		{"pipe cat -ns", "go test ./... | cat -ns", w + "go test ./... | cat -ns", ReasonAllowlistedCompound},
		{"pipe cat long flags", "git status | cat --number --squeeze-blank", w + "git status | cat --number --squeeze-blank", ReasonAllowlistedCompound},
		{"pipe tr uppercase", "git status --short | tr 'a-z' 'A-Z'", w + "git status --short | 'tr' 'a-z' 'A-Z'", ReasonAllowlistedQuoted},
		{"pipe tr -d", "git branch | tr -d ' '", w + "git branch | 'tr' '-d' ' '", ReasonAllowlistedQuoted},
		{"pipe tr -dc", "git log --oneline | tr -dc 'a-zA-Z0-9'", w + "git log --oneline | 'tr' '-dc' 'a-zA-Z0-9'", ReasonAllowlistedQuoted},
		{"pipe tr -s one arg", "git status | tr -s ' '", w + "git status | 'tr' '-s' ' '", ReasonAllowlistedQuoted},
		{"pipe tr -s two args", "git status | tr -s ' ' ','", w + "git status | 'tr' '-s' ' ' ','", ReasonAllowlistedQuoted},
		{"pipe tr -ds two args", "git status | tr -ds ' ' ','", w + "git status | 'tr' '-ds' ' ' ','", ReasonAllowlistedQuoted},
		{"pipe tr unquoted", "git status | tr a b", w + "git status | tr a b", ReasonAllowlistedCompound},
		{"pipe tr newline escape in single quotes", `git status | tr '\n' ' '`, w + `git status | 'tr' '\n' ' '`, ReasonAllowlistedQuoted},
		{"pipe tr with --", "git status | tr -- - _", w + "git status | tr -- - _", ReasonAllowlistedCompound},
		{"pipe tr and head", "git log --oneline | tr 'A-Z' 'a-z' | head -5", w + "git log --oneline | 'tr' 'A-Z' 'a-z' | head -5", ReasonAllowlistedQuoted},
	}
	for _, tc := range accept {
		t.Run(tc.name, func(t *testing.T) {
			d := Decide(tc.cmd, exe)
			if !d.Rewrite || d.Command != tc.want || d.Reason != tc.reason {
				t.Fatalf("Decide(%q) = %+v, want command=%q reason=%s", tc.cmd, d, tc.want, tc.reason)
			}
		})
	}
	refuse := []string{
		"git status | cat /etc/passwd",
		"git status | cat -n /etc/passwd",
		"git status | cat -- /etc/passwd",
		"git status | cat -",
		"git status | cat -z",
		"git status | cat --help",
		"cat main.go | cat",
		"cat main.go | tr a b",
		"git status | tr",
		"git status | tr -d",
		"git status | tr a",
		"git status | tr -d a b",
		"git status | tr a b c",
		"git status | tr -x a b",
		"git status | tr --help",
		`git status | tr "" a`,
		`git status | tr "$HOME" x`,
		`git status | tr "$(id)" x`,
		"git status | tr a b > out.txt",
		"git status | tr a b &",
	}
	for _, cmd := range refuse {
		t.Run("refuse/"+cmd, func(t *testing.T) {
			if d := Decide(cmd, exe); d.Rewrite {
				t.Fatalf("Decide(%q) rewrote unexpectedly: %+v", cmd, d)
			}
		})
	}
}
