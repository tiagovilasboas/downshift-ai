// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func gitShowHead(body string) string {
	return "commit 1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b\n" +
		"Author: Dev <dev@example.test>\n" +
		"Date:   Mon Dec 21 10:00:00 2026 -0300\n\n" +
		"    " + body + "\n"
}

func TestGitShowRenameOnlyCommitCompacts(t *testing.T) {
	var b strings.Builder
	b.WriteString(gitShowHead("move packages"))
	b.WriteString("\n")
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "diff --git a/old/f%d.go b/new/f%d.go\nsimilarity index 100%%\nrename from old/f%d.go\nrename to new/f%d.go\n", i, i, i, i)
	}
	in := []byte(b.String())
	if !isGitShow(in) {
		t.Fatalf("rename-only commit not recognised as git show")
	}
	out, ok, reason := compressGitShow(in)
	if !ok || len(out) >= len(in) {
		t.Fatalf("not compacted: ok=%v reason=%q", ok, reason)
	}
	for _, want := range []string{"commit 1a2b3c4d", "Author: Dev", "move packages", "rename: old/f0.go -> new/f0.go", "40 files changed"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output lost %q:\n%s", want, out)
		}
	}
}

func TestGitShowMergeCommitKeepsConflictAndSecrets(t *testing.T) {
	in := []byte(gitShowHead("merge branch") + "\n" +
		"diff --cc app.go\nindex 111..222..333\n--- a/app.go\n+++ b/app.go\n@@@ -1,3 -1,3 +1,5 @@@\n" +
		"  package app\n" +
		"++<<<<<<< HEAD\n" +
		" +token = \"abc\"\n" +
		"++=======\n" +
		"++>>>>>>> topic\n")
	out, _, _ := compressGitShow(in)
	for _, want := range []string{"<<<<<<< HEAD", "=======", ">>>>>>> topic", "token = \"abc\""} {
		if !strings.Contains(string(out), want) {
			t.Errorf("merge output dropped %q:\n%s", want, out)
		}
	}
}

func TestGitShowNotACommitIsNotMisclassified(t *testing.T) {
	in := []byte("commit your changes before you leave\nthen push them\n")
	if isGitShow(in) {
		t.Fatalf("plain prose starting with \"commit \" classified as git show")
	}
}
