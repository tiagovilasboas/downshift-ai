// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

func ghRunRow(status, concl, title, workflow, branch, id string) string {
	return strings.Join([]string{status, concl, title, workflow, branch, "push", id, "2m14s", "2026-12-01T18:19:28Z"}, "\t") + "\n"
}

var ghLongTitle = "Compact Maven reactor builds and the mvnd daemon output into one summary line per module"

func TestCompressGhRunList(t *testing.T) {
	cases := []struct {
		name, in string
		applied  bool
		want     []string // lines the output carries
		absent   []string
	}{
		{
			name: "runs of one commit share one title line",
			in: ghRunRow("completed", "success", "Add a thing (#1)", "CodeQL", "main", "101") +
				ghRunRow("completed", "success", "Add a thing (#1)", "ci", "main", "102") +
				ghRunRow("completed", "cancelled", "Fix a thing", "ci", "feat/x", "103") +
				ghRunRow("in_progress", "", "Fix a thing", "CodeQL", "feat/x", "104"),
			applied: true,
			want: []string{"4 runs: 2 ok, 1 cancelled, 1 in_progress\n", "Add a thing (#1) (main)\n  ok CodeQL #101 2m14s\n  ok ci #102 2m14s\n",
				"Fix a thing (feat/x)\n  cancelled ci #103 2m14s\n  in_progress CodeQL #104 2m14s\n"},
			absent: []string{"push", "2026-12-01", "completed"},
		},
		{
			name:    "a long title is cut",
			in:      strings.Repeat(ghRunRow("completed", "success", ghLongTitle, "ci", "main", "101"), 2),
			applied: true,
			want:    []string{"Compact Maven reactor builds and the mvnd daemon output into... (main)\n"},
		},
		{
			name: "a failed run keeps its event, age and whole title",
			in: ghRunRow("completed", "success", ghLongTitle, "CodeQL", "main", "101") +
				ghRunRow("completed", "failure", ghLongTitle, "ci", "main", "102") +
				ghRunRow("completed", "success", "Other", "ci", "main", "103"),
			applied: true,
			want:    []string{"3 runs: 2 ok, 1 FAIL\n", ghLongTitle + " (main)\n", "  FAIL ci #102 2m14s push 2026-12-01T18:19:28Z\n"},
		},
		{
			name: "a timed out run is a failure",
			in: strings.Repeat(ghRunRow("completed", "success", "Slow suite", "CodeQL", "main", "100"), 3) +
				ghRunRow("completed", "timed_out", "Slow suite", "ci", "main", "101"),
			applied: true,
			want:    []string{"  FAIL timed_out ci #101 2m14s push 2026-12-01T18:19:28Z\n"},
		},
		{
			name:    "a danger word in the title keeps the title whole",
			in:      strings.Repeat(ghRunRow("completed", "success", ghLongTitle+" when the build fails", "ci", "main", "101"), 2),
			applied: true,
			want:    []string{ghLongTitle + " when the build fails (main)\n"},
		},
		{
			name: "an unexpected column count keeps raw",
			in:   strings.Repeat("completed\tsuccess\tAdd a thing\tci\tmain\tpush\t101\t2m14s\t5m\textra\n", 3),
		},
		{
			name: "a header line keeps raw",
			in:   "Showing runs from all workflows\n" + strings.Repeat(ghRunRow("completed", "success", "Add a thing", "ci", "main", "101"), 3),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, applied, reason := compressGhRunList([]byte(tc.in))
			assertGhList(t, tc.in, string(out), applied, tc.applied, reason, tc.want, tc.absent)
		})
	}
}

func TestCompressGhPrList(t *testing.T) {
	row := func(n, title, branch, state string) string {
		return n + "\t" + title + "\t" + branch + "\t" + state + "\t2026-12-01T18:29:26Z\n"
	}
	cases := []struct {
		name, in string
		applied  bool
		want     []string
	}{
		{
			name:    "number, state, title and branch",
			in:      row("295", "Summarise binary bodies", "feat/fetch-binary-body", "OPEN") + row("294", "Compact wget downloads", "feat/wget", "MERGED"),
			applied: true,
			want:    []string{"#295 open Summarise binary bodies (feat/fetch-binary-body)\n#294 merged Compact wget downloads (feat/wget)\n"},
		},
		{
			name:    "a long title is cut",
			in:      row("1", ghLongTitle+" and more words past the limit", "feat/x", "OPEN"),
			applied: true,
			want:    []string{"#1 open " + ghLongTitle[:80] + "... (feat/x)\n"},
		},
		{
			name:    "a title with a danger word stays whole",
			in:      row("1", ghLongTitle+" so the error is gone", "feat/x", "OPEN"),
			applied: true,
			want:    []string{ghLongTitle + " so the error is gone (feat/x)\n"},
		},
		{name: "an unexpected column count keeps raw", in: strings.Repeat("12\tAdd a thing to the parser\tfeat/parser\tOPEN\n", 3)},
		{name: "a state that is not a gh state keeps raw", in: row("12", "Add a thing", "feat/x", "open")},
		{name: "a number that is not a number keeps raw", in: row("#12", "Add a thing", "feat/x", "OPEN")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, applied, reason := compressGhPrList([]byte(tc.in))
			assertGhList(t, tc.in, string(out), applied, tc.applied, reason, tc.want, nil)
		})
	}
}

func TestCompressGhIssueList(t *testing.T) {
	row := func(n, state, title, labels string) string {
		return n + "\t" + state + "\t" + title + "\t" + labels + "\t2026-11-19T14:20:13Z\n"
	}
	cases := []struct {
		name, in string
		applied  bool
		want     []string
	}{
		{
			name:    "number, state, title and labels",
			in:      row("166", "CLOSED", "glab output grows", "bug, good first issue") + row("21", "OPEN", "Spike routers", ""),
			applied: true,
			want:    []string{"#166 closed glab output grows [bug, good first issue]\n#21 open Spike routers\n"},
		},
		{
			name:    "a long title is cut",
			in:      row("1", "OPEN", ghLongTitle+" and more words past the limit", "bug"),
			applied: true,
			want:    []string{"#1 open " + ghLongTitle[:80] + "... [bug]\n"},
		},
		{name: "an unexpected column count keeps raw", in: strings.Repeat("12\tOPEN\tAdd a thing\tbug\n", 3)},
		{name: "a state that is not a gh state keeps raw", in: row("12", "open", "Add a thing", "bug")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, applied, reason := compressGhIssueList([]byte(tc.in))
			assertGhList(t, tc.in, string(out), applied, tc.applied, reason, tc.want, nil)
		})
	}
}

func assertGhList(t *testing.T, in, out string, applied, wantApplied bool, reason string, want, absent []string) {
	t.Helper()
	if applied != wantApplied {
		t.Fatalf("applied = %v, want %v (%s)\n%s", applied, wantApplied, reason, out)
	}
	if !applied {
		if out != in {
			t.Fatalf("raw output changed:\n%s", out)
		}
		return
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
	for _, a := range absent {
		if strings.Contains(out, a) {
			t.Errorf("output keeps %q:\n%s", a, out)
		}
	}
}
