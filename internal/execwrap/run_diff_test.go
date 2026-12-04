// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDiffScript prints a unified diff whose dropped context outweighs the
// footer, then exits with code.
func fakeDiffScript(t *testing.T, code string) string {
	ctx := strings.Repeat("x", 120)
	body := "--- a.txt\t2026-11-30 10:00:00\n+++ b.txt\t2026-11-30 10:00:00\n@@ -1,7 +1,7 @@\n" +
		" one " + ctx + "\n two\n three\n-four\n+FOUR\n five\n six\n seven " + ctx + "\n"
	path := filepath.Join(t.TempDir(), "diff.out")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return "cat '" + path + "'; exit " + code
}

// diff exits 1 when the files differ: that is its answer, so the run compacts
// and the exit code stays 1.
func TestRun_DiffExitOneCompacts(t *testing.T) {
	fakeBin(t, "diff", fakeDiffScript(t, "1"))
	var out, errb bytes.Buffer
	r := Run([]string{"diff", "-u", "a.txt", "b.txt"}, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true})
	if r.ExitCode != 1 || !r.Compacted {
		t.Fatalf("result %+v stdout=%q", r, out.String())
	}
	if strings.Contains(out.String(), " one ") || !strings.Contains(out.String(), "+FOUR\n") {
		t.Fatalf("stdout=%q", out.String())
	}
}

// A plain two-operand diff runs as `diff -U0` (the fake exits 2 without it), the
// output compacts and the exit code stays 1.
func TestRun_PlainDiffRunsUnified(t *testing.T) {
	fakeBin(t, "diff", `[ "$1" = "-U0" ] || exit 2; `+fakeDiffScript(t, "1"))
	var out, errb bytes.Buffer
	r := Run([]string{"diff", "a.txt", "b.txt"}, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true})
	if r.ExitCode != 1 || !r.Compacted || !strings.Contains(out.String(), "+FOUR\n") {
		t.Fatalf("result %+v stdout=%q", r, out.String())
	}
}

// Plain diff trouble (exit 2) stays raw.
func TestRun_PlainDiffTroubleStaysRaw(t *testing.T) {
	fakeBin(t, "diff", `echo "diff: a.txt: No such file or directory" >&2; exit 2`)
	var out, errb bytes.Buffer
	r := Run([]string{"diff", "a.txt", "b.txt"}, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true})
	if r.ExitCode != 2 || r.Compacted || !strings.Contains(errb.String(), "No such file") {
		t.Fatalf("result %+v stderr=%q", r, errb.String())
	}
}

func TestDiffRunArgs(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{[]string{"diff", "a", "b"}, "diff -U0 a b"},
		{[]string{"diff", "-r", "a", "b"}, "diff -U0 -r a b"},
		{[]string{"diff", "-u", "a", "b"}, "diff -u a b"},
		{[]string{"diff", "-ru", "a", "b"}, "diff -ru a b"},
		{[]string{"diff", "--unified", "a", "b"}, "diff --unified a b"},
	}
	for _, c := range cases {
		if got := strings.Join(diffRunArgs(c.in), " "); got != c.want {
			t.Errorf("%v: got %q want %q", c.in, got, c.want)
		}
	}
}

// Exit 2 is diff's trouble exit: the output stays raw.
func TestRun_DiffExitTwoStaysRaw(t *testing.T) {
	fakeBin(t, "diff", fakeDiffScript(t, "2"))
	var out, errb bytes.Buffer
	r := Run([]string{"diff", "-u", "a.txt", "b.txt"}, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true})
	if r.ExitCode != 2 || r.Compacted || !strings.Contains(out.String(), " one ") {
		t.Fatalf("result %+v stdout=%q", r, out.String())
	}
}
