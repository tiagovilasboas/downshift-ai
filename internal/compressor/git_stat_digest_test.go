// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

func defaultLog(n int, stat string) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "commit %07x%033x\nAuthor: A <a@b.c>\nDate:   Mon Jan 1 00:00:00 2026 +0000\n\n    subject %d\n", i+1, 0, i)
		if stat != "" {
			b.WriteString("\n" + stat)
		}
		b.WriteString("\n")
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func TestStoredDigestDefaultLog(t *testing.T) {
	stat := " a/x.go | 4 ++--\n b.go   | 2 +-\n 2 files changed, 3 insertions(+), 3 deletions(-)\n"
	cases := []struct {
		name  string
		in    string
		ok    bool
		wants []string
		nots  []string
	}{
		{"short log is one line each", defaultLog(3, ""), true, []string{"0000001 subject 0\n", "0000003 subject 2\n"}, []string{"Author", "more commits"}},
		{"long log keeps the window", defaultLog(25, ""), true, []string{"0000001 subject 0\n", "000000a subject 9\n", "... +15 more commits\n"}, []string{"subject 10"}},
		{"stat shrinks to its totals", defaultLog(2, stat), true, []string{"0000001 subject 0 [2 files +3 -3]\n"}, []string{"x.go"}},
		{"unknown line is not a log", defaultLog(2, "") + "\nstray\n", false, nil, nil},
	}
	for _, tc := range cases {
		d, ok := compressor.StoredDigest([]byte(tc.in), compressor.FormatGitLog, "")
		if ok != tc.ok {
			t.Errorf("%s: ok=%v want %v", tc.name, ok, tc.ok)
			continue
		}
		for _, w := range tc.wants {
			if !strings.Contains(string(d), w) {
				t.Errorf("%s: digest lacks %q:\n%s", tc.name, w, d)
			}
		}
		for _, w := range tc.nots {
			if strings.Contains(string(d), w) {
				t.Errorf("%s: digest keeps %q:\n%s", tc.name, w, d)
			}
		}
	}
}

func TestStoredDigestDiffStat(t *testing.T) {
	sum := " 6 files changed, 20 insertions(+), 4 deletions(-)\n"
	cases := []struct {
		name  string
		in    string
		ok    bool
		wants []string
		nots  []string
	}{
		{"three files in a directory group", " d/a.go | 5 +++--\n d/b.go | 3 ++-\n d/c.go | 2 +-\n top.md | 7 +++\n" + sum, true,
			[]string{" d/ (3 files, ~10 changes)\n", " top.md | 7\n", sum}, []string{"a.go"}},
		{"two files stay listed", " d/a.go | 5 +++--\n d/b.go | 3 ++-\n" + sum, false, nil, nil},
		{"a danger word in a path folds into its group", " d/a.go | 5 +++--\n d/b.go | 3 ++-\n d/c.go | 2 +-\n d/failed_run.go | 9 +++\n" + sum, true,
			[]string{" d/ (4 files, ~19 changes)\n"}, []string{"failed_run.go"}},
		{"root files do not group", " a | 1 +\n b | 1 +\n c | 1 +\n" + sum, false, nil, nil},
		{"a patch is not a stat", "diff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -1 +1 @@\n-a\n+b\n", false, nil, nil},
	}
	for _, tc := range cases {
		d, ok := compressor.StoredDigest([]byte(tc.in), compressor.FormatGitDiff, "")
		if ok != tc.ok {
			t.Errorf("%s: ok=%v want %v:\n%s", tc.name, ok, tc.ok, d)
			continue
		}
		for _, w := range tc.wants {
			if !strings.Contains(string(d), w) {
				t.Errorf("%s: digest lacks %q:\n%s", tc.name, w, d)
			}
		}
		for _, w := range tc.nots {
			if strings.Contains(string(d), w) {
				t.Errorf("%s: digest keeps %q:\n%s", tc.name, w, d)
			}
		}
	}
}
