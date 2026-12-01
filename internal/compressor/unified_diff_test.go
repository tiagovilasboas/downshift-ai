// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

const unifiedDiffSmall = `--- a.txt	2026-11-30 10:00:00
+++ b.txt	2026-11-30 10:00:00
@@ -1,7 +1,7 @@
 one
 two
 three
-four
+FOUR
 five
 six
 seven
`

func TestCompressUnifiedDiffTrimsContext(t *testing.T) {
	r := CompressExit([]byte(unifiedDiffSmall), ModeSafe, 0)
	if r.Format != FormatUnifiedDiff || !r.Applied {
		t.Fatalf("got %s applied=%v (%s)", r.Format, r.Applied, r.Reason)
	}
	want := "--- a.txt\t2026-11-30 10:00:00\n+++ b.txt\t2026-11-30 10:00:00\n@@ -1,7 +1,7 @@\n two\n three\n-four\n+FOUR\n five\n six\n"
	if string(r.Output) != want {
		t.Fatalf("output:\n%s\nwant:\n%s", r.Output, want)
	}
}

func TestCompressUnifiedDiffKeepsRecursiveNotes(t *testing.T) {
	in := "Only in new: README.md\ndiff -ru old/x.txt new/x.txt\n" + unifiedDiffSmall + "Only in old: notes.txt\n"
	r := CompressExit([]byte(in), ModeSafe, 0)
	if !r.Applied {
		t.Fatalf("not applied: %s", r.Reason)
	}
	for _, l := range []string{"Only in new: README.md", "diff -ru old/x.txt new/x.txt", "Only in old: notes.txt", "-four", "+FOUR"} {
		if !strings.Contains(string(r.Output), l+"\n") {
			t.Errorf("lost %q:\n%s", l, r.Output)
		}
	}
}

func TestCompressUnifiedDiffStrayLineStaysRaw(t *testing.T) {
	in := unifiedDiffSmall + "diff: missing.txt: No such file or directory\n"
	if r := CompressExit([]byte(in), ModeSafe, 0); r.Applied {
		t.Fatalf("stray line compacted:\n%s", r.Output)
	}
}

func TestCompressUnifiedDiffSecretStaysRaw(t *testing.T) {
	in := strings.Replace(unifiedDiffSmall, " one\n", " password = hunter2\n", 1)
	if r := CompressExit([]byte(in), ModeSafe, 0); r.Applied {
		t.Fatalf("secret context compacted:\n%s", r.Output)
	}
}

// A large diff becomes the per-file summary git diff prints.
func TestCompressUnifiedDiffLargeSummarises(t *testing.T) {
	var b strings.Builder
	b.WriteString("--- old.txt\t2026-11-30 10:00:00\n+++ new.txt\t2026-11-30 10:00:00\n@@ -1,300 +1,300 @@\n")
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&b, "-line %03d of the old text\n+line %03d of the new text\n", i, i)
	}
	r := CompressExit([]byte(b.String()), ModeSafe, 0)
	if !r.Applied {
		t.Fatalf("not applied: %s", r.Reason)
	}
	want := "new.txt: +300 -300 (1 hunks)\n  @@ -1,300 +1,300 @@\nTotal: 1 files, +300 -300\n"
	if string(r.Output) != want {
		t.Fatalf("output:\n%s", r.Output)
	}
}
