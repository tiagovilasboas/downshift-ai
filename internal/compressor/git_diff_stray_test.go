// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const smallPatch = "diff --git a/a.py b/a.py\nindex 1a2b3c4..5d6e7f8 100644\n--- a/a.py\n+++ b/a.py\n@@ -1,7 +1,7 @@\n def a():\n     k = 0\n     l = 0\n-    x = 1\n+    x = 9\n     y = 2\n     z = 3\n     return x\n"

func TestGitDiffKeepsTextPrintedAfterIt(t *testing.T) {
	const source = "def save(p, d):\n    tmp = p + '.tmp'\n    f = open(tmp, 'w')\n    f.write(d)\n    f.close()\n    os.replace(tmp, p)\n    return p\n"
	if out, ok, _ := compressGitDiff([]byte(smallPatch)); !ok || len(out) >= len(smallPatch) {
		t.Fatal("the patch alone is no longer compacted")
	}
	show := "commit 1234567890abcdef1234567890abcdef12345678\nAuthor: a <a@b.c>\nDate:   now\n\n    msg\n\n"
	for name, in := range map[string]string{
		"small diff": smallPatch + source,
		"large diff": strings.Repeat(smallPatch, gitDiffSummaryMinLines/10) + source,
	} {
		if out, _, reason := compressGitDiff([]byte(in)); !strings.HasSuffix(string(out), source) {
			t.Errorf("%s: text after it was changed (%s)", name, reason)
		}
	}
	if out, _, reason := compressGitShow([]byte(show + smallPatch + source)); !strings.HasSuffix(string(out), source) {
		t.Errorf("git show: text after it was changed (%s)", reason)
	}
}

func TestGitShowBinaryKeepsWhatHappened(t *testing.T) {
	head := "commit 1234567890abcdef1234567890abcdef12345678\nAuthor: a <a@b.c>\nDate:   now\n\n    remove icon\n\n    The licence expired.\n\n"
	in := head +
		"diff --git a/i.png b/i.png\ndeleted file mode 100644\nindex 1a2b3c4..0000000\nBinary files a/i.png and /dev/null differ\n" +
		"diff --git a/n.png b/n.png\nnew file mode 100644\nindex 0000000..1a2b3c4\nBinary files /dev/null and b/n.png differ\n" +
		"diff --git a/o.png b/p.png\nsimilarity index 90%\nrename from o.png\nrename to p.png\nindex 1a2b3c4..5d6e7f8 100644\nBinary files a/o.png and b/p.png differ\n" +
		"diff --git a/m.png b/m.png\nindex 1a2b3c4..5d6e7f8 100644\nBinary files a/m.png and b/m.png differ\n"
	out, ok, reason := compressGitShow([]byte(in))
	if !ok {
		t.Fatal(reason)
	}
	for _, want := range []string{"\nbinary (deleted): i.png\n", "\nbinary (new): n.png\n", "\nbinary (rename): o.png -> p.png\n", "\nbinary: m.png\n", "[... 1 more message line]"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

// Later commits of a git log -p keep their messages and stay compacted.
func TestGitLogPatchMessagesAreNotStrayText(t *testing.T) {
	commit := func(msg string) string {
		return "commit 1234567890abcdef1234567890abcdef12345678\nAuthor: a <a@b.c>\nDate:   now\n\n    " + msg + "\n    second line of " + msg + "\n    third line of " + msg + "\n    last line of " + msg + "\n\n"
	}
	out, ok, reason := compressGitShow([]byte(commit("one") + smallPatch + "\n" + commit("two") + smallPatch))
	if !ok {
		t.Fatal(reason)
	}
	if want := "    two\n    second line of two\n    third line of two\n    last line of two\n"; !strings.Contains(string(out), want) {
		t.Errorf("message changed, missing %q in:\n%s", want, out)
	}
}
