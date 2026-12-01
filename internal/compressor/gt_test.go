// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"
	"testing"
)

// gt log keeps every branch, commit and junction; only the rail-only lines go
// and each age joins its branch line.
func TestCompressGtLogFoldsRails(t *testing.T) {
	in := readPHPUnitFixture(t, "gt_log_stack_clean.txt")
	r := CompressExit(in, ModeSafe, 0)
	if !r.Applied || r.Format != FormatGtLog {
		t.Fatalf("not compacted: applied=%v format=%s reason=%q", r.Applied, r.Format, r.Reason)
	}
	want := "◉ auth-docs (current) · 2 seconds ago\n" +
		"│ f6c5013 - docs: more\n" +
		"│ d1a4d8f - feat: auth-docs\n" +
		"◯ auth-ui (needs restack) · 57 seconds ago\n" +
		"│ b5cb8f7 - feat: auth-ui\n" +
		"│  ◯ side-fix · 1 second ago\n" +
		"│  │ ab7169f - fix: side\n" +
		"├──┘\n" +
		"◯ auth-api · 1 second ago\n" +
		"│ 5cbe5a1 - fix: api\n" +
		"│ c5a7d17 - feat: auth-api\n" +
		"◯ main · 58 seconds ago\n" +
		"│ e418c09 - init\n"
	if string(r.Output) != want {
		t.Fatalf("output differs\n got: %q\nwant: %q", r.Output, want)
	}
}

// A line the graph grammar does not name (a PR line) stays as printed; an
// age line not right under its branch is not moved.
func TestCompressGtLogKeepsOtherLines(t *testing.T) {
	in := "◯ auth-ui\n│ 3 minutes ago\n│ \n│ PR #12 (Draft) Add auth UI\n│ b5cb8f7 - feat: auth-ui\n│\n◯ main\n│ 1 hour ago\n│\n│ 2 hours ago\n"
	out, applied, _ := compressGtLog([]byte(in))
	want := "◯ auth-ui · 3 minutes ago\n│ PR #12 (Draft) Add auth UI\n│ b5cb8f7 - feat: auth-ui\n◯ main · 1 hour ago\n│ 2 hours ago\n"
	if !applied || string(out) != want {
		t.Fatalf("got %q", out)
	}
}

// gt's own error (an uninitialised repository) is not a graph and stays raw.
func TestCompressGtLogErrorStaysRaw(t *testing.T) {
	in := readPHPUnitFixture(t, "gt_log_uninitialized.txt")
	if isGtLog(in) {
		t.Fatal("error output detected as gt log")
	}
	if r := CompressExit(in, ModeSafe, 1); r.Applied || !bytes.Equal(r.Output, in) {
		t.Fatalf("error changed: %q", r.Reason)
	}
}

// gt status passes through to git; behind its two-line preamble the git
// status compressor reads git's own output.
func TestCompressGtPassthroughReadsGit(t *testing.T) {
	in := readPHPUnitFixture(t, "gt_status_dirty.txt")
	r := CompressExit(in, ModeSafe, 0)
	if !r.Applied || r.Format != FormatGitStatus {
		t.Fatalf("not compacted: applied=%v format=%s reason=%q", r.Applied, r.Format, r.Reason)
	}
	out := string(r.Output)
	if strings.Contains(out, "Passing command through") || !strings.Contains(out, "a.txt") {
		t.Fatalf("output = %q", out)
	}
	if got := stripGtPassthrough([]byte("Running: \"git status\"\n\nOn branch x\n")); string(got) != "Running: \"git status\"\n\nOn branch x\n" {
		t.Fatalf("partial preamble stripped: %q", got)
	}
}
