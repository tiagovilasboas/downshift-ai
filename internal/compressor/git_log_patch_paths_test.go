// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"testing"
)

const gitPatchCommitHead = "commit 5555555555555555555555555555555555555555\nAuthor: A <a@example.com>\nDate:   Sun Nov 29 09:00:00 2026 -0300\n\n    s\n\n"

// git quotes a non-ASCII name (C-style, octal bytes) and adds a tab after a
// ---/+++ name with a space; a name holding " b/" makes the header split two
// ways. Each file keeps its own counts under its real name.
const gitPatchQuotedSample = gitPatchCommitHead +
	"diff --git a/aaa.txt b/aaa.txt\nnew file mode 100644\nindex 0000000..01e79c3\n--- /dev/null\n+++ b/aaa.txt\n@@ -0,0 +1,3 @@\n+1\n+2\n+3\n" +
	"diff --git \"a/b\\303\\247d.txt\" \"b/b\\303\\247d.txt\"\nnew file mode 100644\nindex 0000000..8a1218a\n--- /dev/null\n+++ \"b/b\\303\\247d.txt\"\n@@ -0,0 +1,5 @@\n+1\n+2\n+3\n+4\n+5\n" +
	"diff --git a/x b/y.txt b/x b/y.txt\nnew file mode 100644\nindex 0000000..422c2b7\n--- /dev/null\n+++ b/x b/y.txt\t\n@@ -0,0 +1,2 @@\n+a\n+b\n"

func TestGitLogPatchDigestPaths(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
	}{
		{"quoted and ambiguous names", gitPatchQuotedSample,
			"5555555 s [3 files +10 -0]\n  aaa.txt +3 -0 (new)\n  bçd.txt +5 -0 (new)\n  x b/y.txt +2 -0 (new)\n"},
		{"quoted file first",
			gitPatchCommitHead + "diff --git \"a/\\303\\247.go\" \"b/\\303\\247.go\"\nindex 1..2 100644\n--- \"a/\\303\\247.go\"\n+++ \"b/\\303\\247.go\"\n@@ -1 +1 @@\n-a\n+b\n" +
				"diff --git a/z.go b/z.go\nindex 1..2 100644\n--- a/z.go\n+++ b/z.go\n@@ -1,2 +1 @@\n-a\n b\n",
			"5555555 s [2 files +1 -2]\n  ç.go +1 -1\n  z.go +0 -1\n"},
		{"rename",
			gitPatchCommitHead + "diff --git a/aaa.txt b/ccc.txt\nsimilarity index 100%\nrename from aaa.txt\nrename to ccc.txt\n",
			"5555555 s [1 file +0 -0]\n  ccc.txt +0 -0 (renamed from aaa.txt)\n"},
		{"rename with edits and quoted names",
			gitPatchCommitHead + "diff --git a/old b/x \"b/n\\303\\251w\"\nsimilarity index 90%\nrename from old b/x\nrename to \"n\\303\\251w\"\nindex 1..2 100644\n--- a/old b/x\t\n+++ \"b/n\\303\\251w\"\n@@ -1 +1 @@\n-a\n+b\n",
			"5555555 s [1 file +1 -1]\n  néw +1 -1 (renamed from old b/x)\n"},
		{"mode only",
			gitPatchCommitHead + "diff --git a/x b/y.txt b/x b/y.txt\nold mode 100644\nnew mode 100755\n",
			"5555555 s [1 file +0 -0]\n  x b/y.txt +0 -0 (mode changed)\n"},
		{"deleted quoted file",
			gitPatchCommitHead + "diff --git \"a/\\303\\247\" \"b/\\303\\247\"\ndeleted file mode 100644\nindex 1..0\n--- \"a/\\303\\247\"\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-a\n-b\n",
			"5555555 s [1 file +0 -2]\n  ç +0 -2 (deleted)\n"},
		{"binary patch",
			gitPatchCommitHead + "diff --git a/i.png b/i.png\nnew file mode 100644\nindex 0000000..1a2b3c4\nGIT binary patch\nliteral 5\nMcmZQzWMXFk0001w000\n\nliteral 0\nHcmV?d00001\n\n",
			"5555555 s [1 file +0 -0]\n  i.png binary (new)\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := gitLogPatchDigest([]byte(tc.in))
			if !ok {
				t.Fatal("digest refused")
			}
			if string(got) != tc.want {
				t.Fatalf("digest:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// A shape the reader cannot prove refuses the whole log, never a guess.
func TestGitLogPatchDigestRefusesUnprovenShapes(t *testing.T) {
	file := "diff --git a/x b/x\nindex 1..2 100644\n--- a/x\n+++ b/x\n"
	for name, in := range map[string]string{
		"unknown header line":   gitPatchCommitHead + "diff --git a/x b/x\nindex 1..2 100644\nsomething new\n--- a/x\n+++ b/x\n@@ -1 +1 @@\n-a\n+b\n",
		"no prefix header":      gitPatchCommitHead + "diff --git x x\nindex 1..2 100644\n--- x\n+++ x\n@@ -1 +1 @@\n-a\n+b\n",
		"ambiguous, no name":    gitPatchCommitHead + "diff --git a/p b/q b/r\nold mode 100644\nnew mode 100755\n",
		"bad quoting":           gitPatchCommitHead + "diff --git \"a/\\q\" \"b/\\q\"\nold mode 100644\nnew mode 100755\n",
		"combined diff":         gitPatchCommitHead + "diff --cc x\nindex 1,2..3\n--- a/x\n+++ b/x\n@@@ -1,1 -1,1 +1,1 @@@\n- a\n +b\n",
		"short hunk":            gitPatchCommitHead + file + "@@ -1,3 +1,3 @@\n-a\n+b\n",
		"long hunk":             gitPatchCommitHead + file + "@@ -1 +1 @@\n-a\n+b\n+c\n",
		"line after hunk":       gitPatchCommitHead + file + "@@ -1 +1 @@\n-a\n+b\nstray\n",
		"unknown line in hunk":  gitPatchCommitHead + file + "@@ -1,2 +1,2 @@\n-a\n+b\n~c\n",
		"hunk cut by next file": gitPatchCommitHead + file + "@@ -1,2 +1,2 @@\n-a\n+b\n" + file + "@@ -1 +1 @@\n-a\n+b\n",
		"plus path without b/":  gitPatchCommitHead + "diff --git a/p b/q b/r\nindex 1..2\n--- a/p\n+++ c/r\n@@ -1 +1 @@\n-a\n+b\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got, ok := gitLogPatchDigest([]byte(in)); ok {
				t.Errorf("digest = %q, want refused", got)
			}
		})
	}
}

func TestGitUnquote(t *testing.T) {
	for in, want := range map[string]string{
		`"b\303\247d.txt"`: "bçd.txt",
		`"a\"b\\c"`:        `a"b\c`,
		`"t\tn\n"`:         "t\tn\n",
	} {
		got, rest, ok := gitUnquote(in)
		if !ok || rest != "" || got != want {
			t.Errorf("gitUnquote(%s) = %q, %q, %v; want %q", in, got, rest, ok, want)
		}
	}
	for _, in := range []string{`"open`, `"bad\q"`, `"\39"`} {
		if _, _, ok := gitUnquote(in); ok {
			t.Errorf("gitUnquote(%s) accepted", in)
		}
	}
}
