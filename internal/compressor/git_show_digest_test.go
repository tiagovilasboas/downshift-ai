// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildLargeGitShowFixture(files, linesPerFile int) string {
	var b strings.Builder
	b.WriteString("commit 0123456789abcdef0123456789abcdef01234567 (HEAD -> main)\n")
	b.WriteString("Author: Tiago Vilas Boas <author@example.com>\n")
	b.WriteString("Date:   Sat Dec 5 12:00:00 2026 -0300\n\n")
	b.WriteString("    feat(compressor): add stored digest for git show\n\n")
	b.WriteString("    Longer body paragraph describing the change.\n\n")
	for f := 0; f < files; f++ {
		path := fmt.Sprintf("internal/pkg/file_%02d.go", f)
		fmt.Fprintf(&b, "diff --git a/%s b/%s\n", path, path)
		b.WriteString("index 1234567..89abcdef 100644\n")
		fmt.Fprintf(&b, "--- a/%s\n", path)
		fmt.Fprintf(&b, "+++ b/%s\n", path)
		fmt.Fprintf(&b, "@@ -1,%d +1,%d @@\n", linesPerFile+1, linesPerFile+2)
		b.WriteString(" package pkg\n")
		for i := 0; i < linesPerFile; i++ {
			fmt.Fprintf(&b, "-oldLine%d := %d\n", i, i)
			fmt.Fprintf(&b, "+newLine%d := %d\n", i, i+1)
		}
		b.WriteString("+extra := true\n")
	}
	return b.String()
}

func TestGitShowStoredDigest_LargeCommit(t *testing.T) {
	raw := buildLargeGitShowFixture(3, 25)
	if len(raw) <= StoredDigestBudget {
		t.Fatalf("fixture too small: %d bytes", len(raw))
	}
	got, ok := StoredDigest([]byte(raw), FormatGitShow, "")
	if !ok {
		t.Fatal("StoredDigest(FormatGitShow) refused large git show")
	}
	want := `commit 0123456789abcdef0123456789abcdef01234567 (HEAD -> main)
Author: Tiago Vilas Boas <author@example.com>
Date:   Sat Dec 5 12:00:00 2026 -0300
    feat(compressor): add stored digest for git show
[3 files +78 -75]
  internal/pkg/file_00.go +26 -25
  internal/pkg/file_01.go +26 -25
  internal/pkg/file_02.go +26 -25
`
	if string(got) != want {
		t.Fatalf("digest:\n%s\nwant:\n%s", got, want)
	}
	if len(got)*4 >= len(raw) {
		t.Errorf("expected >75%% reduction: %d -> %d bytes", len(raw), len(got))
	}
}

func TestGitShowStoredDigest_CapsFilesAndFileKinds(t *testing.T) {
	var b strings.Builder
	b.WriteString("commit 2222222222222222222222222222222222222222\n")
	b.WriteString("Author: Tiago Vilas Boas <author@example.com>\n")
	b.WriteString("Date:   Sat Dec 5 12:00:00 2026 -0300\n\n")
	b.WriteString("    chore: many files\n\n")
	b.WriteString("diff --git a/added.go b/added.go\nnew file mode 100644\nindex 0000000..1111111\n--- /dev/null\n+++ b/added.go\n@@ -0,0 +1,2 @@\n+package x\n+var a = 1\n")
	b.WriteString("diff --git a/gone.go b/gone.go\ndeleted file mode 100644\nindex 1111111..0000000\n--- a/gone.go\n+++ /dev/null\n@@ -1 +0,0 @@\n-old\n")
	b.WriteString("diff --git a/img.png b/img.png\nindex 1111111..2222222 100644\nBinary files a/img.png and b/img.png differ\n")
	for i := 0; i < gitPatchFilesShown; i++ {
		fmt.Fprintf(&b, "diff --git a/f%02d.go b/f%02d.go\n--- a/f%02d.go\n+++ b/f%02d.go\n@@ -1 +1 @@\n-a\n+b\n", i, i, i, i)
	}
	got, ok := StoredDigest([]byte(b.String()), FormatGitShow, "")
	if !ok {
		t.Fatal("StoredDigest refused >12-file git show")
	}
	out := string(got)
	for _, want := range []string{
		"[15 files +14 -13]",
		"  added.go +2 -0 (new)",
		"  gone.go +0 -1 (deleted)",
		"  img.png binary",
		"  ... +3 more files\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in digest:\n%s", want, out)
		}
	}
}

func TestGitShowStoredDigest_PreservesSmallCorpus(t *testing.T) {
	for _, name := range []string{
		"gitshow_head.txt",
		"gitshow_danger_word.txt",
		"gitshow_context_secret.txt",
	} {
		in, err := os.ReadFile(filepath.Join("testdata", "corpus", name))
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := StoredDigest(in, FormatGitShow, ""); ok {
			t.Errorf("%s: expected small fixture refused, got %q", name, got)
		}
	}
}

func TestGitShowStoredDigest_RefusesUnsafeShapes(t *testing.T) {
	largeShow := buildLargeGitShowFixture(3, 25)
	fileDump := "package main\n" + strings.Repeat("var line = \"raw file dump from git show sha:path\"\n", 80)
	gpgSigned := strings.Replace(largeShow, "Author:", "gpg: Signature made Sat Dec 5 12:00:00 2026\nAuthor:", 1)
	combinedMerge := "commit 3333333333333333333333333333333333333333\nMerge: 1111111 2222222\nAuthor: A <a@example.com>\nDate:   Sat Dec 5 12:00:00 2026 -0300\n\n    Merge branch 'feat'\n\ndiff --cc main.go\n" + strings.Repeat("++added line\n", 150)
	truncated := largeShow[:len(largeShow)-40]
	withSecret := largeShow + "diff --git a/cfg.go b/cfg.go\n--- a/cfg.go\n+++ b/cfg.go\n@@ -1 +1 @@\n-old = 1\n+api_key = \"supersecret\"\n"
	statOnly := "commit 4444444444444444444444444444444444444444\nAuthor: A <a@example.com>\nDate:   Sat Dec 5 12:00:00 2026 -0300\n\n    stat only\n\n" + strings.Repeat(" pkg/f.go | 2 +-\n", 150) + " 150 files changed, 150 insertions(+), 150 deletions(-)\n"

	for name, in := range map[string]string{
		"sha:path file dump": fileDump,
		"gpg signature":      gpgSigned,
		"combined merge":     combinedMerge,
		"truncated hunk":     truncated,
		"secret value":       withSecret,
		"stat only":          statOnly,
	} {
		if got, ok := StoredDigest([]byte(in), FormatGitShow, ""); ok {
			t.Errorf("%s: expected refused, got %q", name, got)
		}
	}
}
