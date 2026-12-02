// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

const gitLogPatchSample = `commit 1111111111111111111111111111111111111111 (HEAD -> main)
Author: A <a@example.com>
Date:   Mon Nov 30 10:28:55 2026 -0300

    feat: add parser

    Longer body line.

diff --git a/parse.go b/parse.go
new file mode 100644
index 0000000..1a2b3c4
--- /dev/null
+++ b/parse.go
@@ -0,0 +1,3 @@
+package parse
+
+++ counter
diff --git a/old.txt b/old.txt
deleted file mode 100644
index 1a2b3c4..0000000
--- a/old.txt
+++ /dev/null
@@ -1,2 +0,0 @@
-one
--- two
diff --git a/logo.png b/logo.png
index 1a2b3c4..5d6e7f8 100644
Binary files a/logo.png and b/logo.png differ

commit 2222222222222222222222222222222222222222
Author: A <a@example.com>
Date:   Sun Nov 29 09:00:00 2026 -0300

    fix: keep context

diff --git a/main.go b/main.go
index 1a2b3c4..5d6e7f8 100644
--- a/main.go
+++ b/main.go
@@ -1,4 +1,4 @@
 package main
-var x = 1
+var x = 2
 // end
\ No newline at end of file
`

func TestGitLogPatchDigest(t *testing.T) {
	got, ok := gitLogPatchDigest([]byte(gitLogPatchSample))
	if !ok {
		t.Fatal("digest refused a git log -p run")
	}
	want := `1111111 (HEAD -> main) feat: add parser [3 files +3 -2]
  parse.go +3 -0 (new)
  old.txt +0 -2 (deleted)
  logo.png binary
2222222 fix: keep context [1 file +1 -1]
  main.go +1 -1
`
	if string(got) != want {
		t.Fatalf("digest:\n%s\nwant:\n%s", got, want)
	}
}

func TestGitLogPatchDigestReachedFromLogDigest(t *testing.T) {
	got, ok := StoredDigest([]byte(gitLogPatchSample), FormatGitLog, "")
	if !ok || !strings.HasPrefix(string(got), "1111111 (HEAD -> main) feat: add parser [3 files") {
		t.Fatalf("StoredDigest(git log -p) = %q, %v", got, ok)
	}
}

func TestGitLogPatchDigestCapsFiles(t *testing.T) {
	var b strings.Builder
	b.WriteString("commit 3333333333333333333333333333333333333333\nAuthor: A <a@example.com>\nDate:   Sun Nov 29 09:00:00 2026 -0300\n\n    chore: many\n\n")
	for i := range gitPatchFilesShown + 3 {
		fmt.Fprintf(&b, "diff --git a/f%02d b/f%02d\n--- a/f%02d\n+++ b/f%02d\n@@ -1 +1 @@\n-a\n+b\n", i, i, i, i)
	}
	got, ok := gitLogPatchDigest([]byte(b.String()))
	if !ok {
		t.Fatal("digest refused")
	}
	if !strings.Contains(string(got), "[15 files +15 -15]") || !strings.HasSuffix(string(got), "  ... +3 more files\n") {
		t.Fatalf("digest:\n%s", got)
	}
}

func TestGitLogPatchDigestRefuses(t *testing.T) {
	for name, in := range map[string]string{
		"no patch":     "commit 4444444444444444444444444444444444444444\nAuthor: A <a@example.com>\nDate:   Sun Nov 29 09:00:00 2026 -0300\n\n    plain\n",
		"not a log":    "diff --git a/x b/x\n+y\n",
		"unknown line": "commit 4444444444444444444444444444444444444444\nAuthor: A <a@example.com>\ngpg: Signature made\n\n    s\n\ndiff --git a/x b/x\n+y\n",
		"no author":    "commit 4444444444444444444444444444444444444444\nDate:   Sun Nov 29 09:00:00 2026 -0300\n\n    s\n\ndiff --git a/x b/x\n+y\n",
	} {
		if got, ok := gitLogPatchDigest([]byte(in)); ok {
			t.Errorf("%s: digest = %q, want refused", name, got)
		}
	}
}
