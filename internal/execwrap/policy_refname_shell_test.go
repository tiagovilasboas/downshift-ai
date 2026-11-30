// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// posixShells are /bin/sh and, when installed, bash and zsh with no startup
// files: the shells a POSIX-dialect harness runs commands in.
func posixShells() map[string][]string {
	shells := map[string][]string{"sh": {"/bin/sh", "-c"}}
	if p, err := exec.LookPath("bash"); err == nil {
		shells["bash"] = []string{p, "--norc", "--noprofile", "-c"}
	}
	if p, err := exec.LookPath("zsh"); err == nil {
		shells["zsh"] = []string{p, "-f", "-c"}
	}
	return shells
}

// argvIn asks one shell to split words the way it would run them.
func argvIn(t *testing.T, shell []string, words string) []string {
	t.Helper()
	out, err := exec.Command(shell[0], append(shell[1:], `printf '%s\0' `+words)...).Output()
	if err != nil {
		t.Fatalf("%s %q: %v", shell[0], words, err)
	}
	got := strings.Split(string(out), "\x00")
	return got[:len(got)-1]
}

// A revision suffix inside a word reaches the program as written in every
// shell, and so does the single-quoted word the rewrite emits.
func TestRevisionSuffixesAreLiteralInShells(t *testing.T) {
	refs := []string{"HEAD~2", "main^", "HEAD^^", "HEAD^2~3", "main~3..HEAD^", "HEAD~1:a/b.go", "@~1", "v1.0~1", "a@^"}
	for name, shell := range posixShells() {
		for _, ref := range refs {
			words, bad := lexWords("git show "+ref, true)
			if bad >= 0 || !words[2].ref {
				t.Fatalf("lexWords(%q) refused at %d", ref, bad)
			}
			if got := argvIn(t, shell, ref); !reflect.DeepEqual(got, []string{ref}) {
				t.Errorf("%s reads %s as %q, want it literal", name, ref, got)
			}
			if got := argvIn(t, shell, QuoteWord(ref)); !reflect.DeepEqual(got, []string{ref}) {
				t.Errorf("%s reads %s as %q, want %q", name, QuoteWord(ref), got, ref)
			}
		}
	}
}
