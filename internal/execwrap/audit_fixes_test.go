// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAudit_SedAndNlPipesPreserveExactOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell pipeline check")
	}
	repo := t.TempDir()
	var content strings.Builder
	for i := 1; i <= 500; i++ {
		fmt.Fprintf(&content, "line %03d\n", i)
	}
	filePath := filepath.Join(repo, "lines.txt")
	if err := os.WriteFile(filePath, []byte(content.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test User"},
		{"add", "lines.txt"},
		{"commit", "-m", "add 500 lines"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	cases := []struct {
		name      string
		command   string
		wantExact string
		wantHas   string
	}{
		{
			name:      "sed range past fold threshold",
			command:   "git show HEAD:lines.txt | sed -n 400,402p",
			wantExact: "line 400\nline 401\nline 402\n",
		},
		{
			name:    "nl numbers all 500 lines",
			command: "git show HEAD:lines.txt | nl -ba",
			wantHas: "   500\tline 500\n",
		},
		{
			name:      "multi-stage grep then sed",
			command:   "git show HEAD:lines.txt | grep line | sed -n 400,402p",
			wantExact: "line 400\nline 401\nline 402\n",
		},
		{
			name:    "multi-stage nl then head",
			command: "git show HEAD:lines.txt | nl -ba | head -3",
			wantHas: "     3\tline 003\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := Decide(tc.command, exe)
			if d.Rewrite {
				t.Fatalf("Decide(%q) rewrote unexpectedly to %q", tc.command, d.Command)
			}
			effective := tc.command
			if d.Rewrite {
				effective = d.Command
			}
			// Run inside the temp git repo so git show reads HEAD:lines.txt.
			unwrappedCmd := exec.Command("sh", "-c", tc.command)
			unwrappedCmd.Dir = repo
			unwrappedOut, err := unwrappedCmd.Output()
			if err != nil {
				t.Fatalf("unwrapped %q failed: %v", tc.command, err)
			}
			effCmd := exec.Command("sh", "-c", effective)
			effCmd.Dir = repo
			effOut, err := effCmd.Output()
			if err != nil {
				t.Fatalf("effective %q failed: %v", effective, err)
			}
			if string(effOut) != string(unwrappedOut) {
				t.Fatalf("stdout mismatch:\n got: %q\nwant: %q", effOut, unwrappedOut)
			}
			if tc.wantExact != "" && string(effOut) != tc.wantExact {
				t.Fatalf("stdout = %q, want %q", effOut, tc.wantExact)
			}
			if tc.wantHas != "" && !strings.Contains(string(effOut), tc.wantHas) {
				t.Fatalf("stdout missing %q:\n%s", tc.wantHas, effOut)
			}
		})
	}
}

func TestAudit_GitGrepReadOnlyAbbrevOptions(t *testing.T) {
	cases := []struct {
		command string
		want    bool
	}{
		// Abbreviated or short pager/write options must be refused (fail-closed).
		{"git grep --op=rm func", false},
		{"git grep --ope=rm func", false},
		{"git grep --open=rm func", false},
		{"git grep --open-f=rm func", false},
		{"git grep --open-files-in-pager=rm func", false},
		{"git grep --open-files-in-pager rm func", false},
		{"git grep --op rm func", false},
		{"git grep --o=rm func", false},
		{"git grep -O func", false},
		{"git grep -Orm func", false},
		{"git grep -nOrm func", false},
		{"git grep --ext-d func", false},
		{"git grep --textc func", false},
		{"git grep --outp=/tmp/x func", false},
		{"git -C repo grep --ope=rm func", false},
		{"git grep -n --ope=rm func | head -5", false},

		// Legitimate read-only git grep flags must keep working.
		{"git grep -n func", true},
		{"git grep -i func", true},
		{"git grep -l func", true},
		{"git grep --line-number func", true},
		{"git grep --fixed-strings func", true},
		{"git grep --count func", true},
		{"git grep --text func", true},
		{"git grep --only-matching func", true},
		{"git grep --extended-regexp func", true},
		{"git grep --or -e a -e b", true},
	}
	for _, tc := range cases {
		t.Run(tc.command, func(t *testing.T) {
			if got := ReadOnly(tc.command); got != tc.want {
				t.Fatalf("ReadOnly(%q) = %v, want %v", tc.command, got, tc.want)
			}
		})
	}
}
