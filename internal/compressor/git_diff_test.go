// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// danglingDiff builds a one-hunk diff: nine lines, line five changed. ctxFirst
// replaces the first context line (which trimming drops), minus and plus
// replace the removed and added line, and tail is appended after the diff.
func danglingDiff(ctxFirst, minus, plus, tail string) string {
	return "diff --git a/h.go b/h.go\nindex abc123..def456 100644\n--- a/h.go\n+++ b/h.go\n" +
		"@@ -1,9 +1,9 @@ func handle() {\n" +
		" " + ctxFirst + "\n c2\n c3\n c4\n-" + minus + "\n+" + plus + "\n c6\n c7\n c8\n c9\n" + tail
}

func TestGitDiffDangerGate(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		applied bool
		reason  string
	}{
		{"context-only danger word compacts", danglingDiff("// handle the error case", "old()", "new()", ""), true, ""},
		{"context-only fail and panic compact", danglingDiff("panic(\"fail\")", "old()", "new()", ""), true, ""},
		{"removed line danger compacts", danglingDiff("c1", "return failed()", "new()", ""), true, ""},
		{"added line danger compacts", danglingDiff("c1", "old()", "return fmt.Errorf(\"x\")", ""), true, ""},
		{"stray error line raw", danglingDiff("c1", "old()", "new()", "error: something broke\n"), false, "git_diff_danger_word_preserved"},
		{"stray warning line raw", danglingDiff("c1", "old()", "new()", "warning: LF will be replaced\n"), false, "git_diff_danger_word_preserved"},
		{"stray indented line after hunk raw", danglingDiff("c1", "old()", "new()", "  warning: indented\n"), false, "git_diff_danger_word_preserved"},
		{"hunk header danger compacts", strings.Replace(danglingDiff("c1", "old()", "new()", ""), "func handle()", "func onError()", 1), true, ""},
		{"file header danger compacts", strings.ReplaceAll(danglingDiff("c1", "old()", "new()", ""), "h.go", "fail.go"), true, ""},
		{"secret on context line raw", danglingDiff("password := \"hunter2\"", "old()", "new()", ""), false, "git_diff_secret_preserved"},
		{"secret on change line compacts (kept verbatim)", danglingDiff("c1", "old()", "token := x", ""), true, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := compressor.CompressExit([]byte(tc.in), compressor.ModeSafe, 0)
			if tc.applied {
				if !res.Applied {
					t.Fatalf("want compacted, got reason=%q", res.Reason)
				}
				for _, l := range strings.Split(tc.in, "\n") {
					if (strings.HasPrefix(l, "+") || strings.HasPrefix(l, "-")) && !strings.Contains(string(res.Output), l+"\n") {
						t.Fatalf("change line %q lost in %q", l, res.Output)
					}
				}
				return
			}
			if res.Applied || string(res.Output) != tc.in {
				t.Fatalf("want raw, got applied=%v reason=%q", res.Applied, res.Reason)
			}
			if res.Reason != tc.reason {
				t.Fatalf("reason=%q, want %q", res.Reason, tc.reason)
			}
		})
	}
}

func TestGitDiffAndShow_NoGainPassesThroughRaw(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{
			name: "git diff without index or excess context",
			in:   "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,3 +1,3 @@\n x\n-old\n+new\n y\n",
		},
		{
			name: "git show without index or excess context",
			in:   "commit 0123456789abcdef0123456789abcdef01234567\nAuthor: Dev <dev@example.com>\nDate: Mon Nov 19 10:00:00 2026 -0300\n\n    fix\n\ndiff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,3 +1,3 @@\n x\n-old\n+new\n y\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := compressor.CompressExit([]byte(tc.in), compressor.ModeSafe, 0)
			if res.Applied || res.Reason != "no_compression_gain" || string(res.Output) != tc.in {
				t.Fatalf("got applied=%v reason=%q out=%q, want raw with no_compression_gain", res.Applied, res.Reason, res.Output)
			}
		})
	}
}

func TestGitPatchLogCommitMessageDanger(t *testing.T) {
	hunk := "diff --git a/a.go b/a.go\nindex 111..222 100644\n--- a/a.go\n+++ b/a.go\n@@ -1,10 +1,11 @@ func handleError()\n" +
		strings.Repeat(" context line\n", 8) +
		"+\treturn fmt.Errorf(\"failed: %w\", err)\n-\tpanic(\"boom\")\n context\n context\n"
	commit := func(sha, msg string) string {
		return "commit " + sha + "\nAuthor: A <a@b.c>\nDate:   Mon Dec 14 10:00:00 2026 +0000\n\n" + msg + "\n\n"
	}
	one, two := strings.Repeat("a", 40), strings.Repeat("b", 40)
	// exact is hunk with the counts its body really has, as git prints it: the
	// body is then used up when the blank line before the next commit arrives.
	exact := strings.Replace(hunk, "-1,10 +1,11", "-1,11 +1,11", 1)
	cases := []struct {
		name    string
		in      string
		exit    int
		applied bool
	}{
		{"danger in later commit message", commit(one, "    add feature") + hunk + commit(two, "    fix failing test\n    handle error paths") + hunk, 0, true},
		{"danger in later commit message after a used-up hunk", commit(one, "    add feature") + exact + "\n" + commit(two, "    fix failing test\n    handle error paths") + exact, 0, true},
		{"danger in hunk content only", commit(one, "    add feature") + hunk + commit(two, "    other") + hunk, 0, true},
		{"nonzero exit stays raw", commit(one, "    add feature") + hunk + commit(two, "    fix failing test") + hunk, 1, false},
		{"danger on stray line stays raw", commit(one, "    add feature") + hunk + commit(two, "    other") + hunk + "fatal: bad object\n", 0, false},
		{"danger on commit line stays raw", commit(one, "    add feature") + hunk + "commit " + two + " (HEAD -> failing)\nAuthor: A <a@b.c>\nDate:   Mon Dec 14 10:00:00 2026 +0000\n\n    other\n\n" + hunk, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := compressor.CompressExit([]byte(tc.in), compressor.ModeSafe, tc.exit)
			if r.Applied != tc.applied {
				t.Fatalf("applied=%v reason=%s", r.Applied, r.Reason)
			}
			if tc.applied && !strings.Contains(string(r.Output), "fix failing test") && strings.Contains(tc.in, "fix failing test") {
				t.Fatalf("commit message dropped: %q", r.Output)
			}
			if !tc.applied && string(r.Output) != tc.in {
				t.Fatal("raw changed")
			}
		})
	}
}
