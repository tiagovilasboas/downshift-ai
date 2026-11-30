// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const statHash = "8de7732663eb042f75d45a15b7aedba7d5ac5dbd"

func TestCompressStatOnly(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{
			"grouped by directory, bars dropped",
			" docs/guides/ccr.md       |  2 +-\n docs/guides/evidence.md  | 14 ++++++++------\n README.md                 |  3 ++-\n 3 files changed, 10 insertions(+), 9 deletions(-)\n",
			"docs/guides: ccr.md 2, evidence.md 14\n.: README.md 3\n3 files changed, 10 insertions(+), 9 deletions(-)\n",
		},
		{
			"rename and binary",
			" internal/{a => b}/x.go                |  4 ++--\n internal/assets/logo.png               | Bin 0 -> 12 bytes\n internal/assets/some_long_name_here.go |  1 +\n 3 files changed, 3 insertions(+), 2 deletions(-)\n",
			".: internal/{a => b}/x.go 4\ninternal/assets: logo.png Bin 0 -> 12 bytes, some_long_name_here.go 1\n3 files changed, 3 insertions(+), 2 deletions(-)\n",
		},
		{
			"single file",
			" cmd/main/some_very_long_file_name.go | 3 ++-\n 1 file changed, 2 insertions(+), 1 deletion(-)\n",
			"cmd/main: some_very_long_file_name.go 3\n1 file changed, 2 insertions(+), 1 deletion(-)\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !isGitStatOnly([]byte(c.in)) {
				t.Fatal("stat block not recognised")
			}
			out, ok, _ := compressGitDiff([]byte(c.in))
			if !ok || string(out) != c.want {
				t.Fatalf("ok=%v got:\n%s\nwant:\n%s", ok, out, c.want)
			}
		})
	}
}

func TestStatOnlyRejectsOtherShapes(t *testing.T) {
	for _, in := range []string{
		"",
		" a.go | 2 +-\n",
		" a.go | 2 +-\n junk\n 1 file changed, 1 insertion(+)\n",
	} {
		if isGitStatOnly([]byte(in)) {
			t.Errorf("accepted %q", in)
		}
	}
}

func TestGitLogWithStat(t *testing.T) {
	head := "commit " + statHash + "\nAuthor: A <a@b.c>\nDate:   Mon Nov 30 2026\n\n    feat: one\n    \n    body line\n\n"
	merge := "commit " + strings.Repeat("b", 40) + "\nMerge: 1 2\nAuthor: A <a@b.c>\nDate:   Mon Nov 30 2026\n\n    Merge branch x\n"
	in := head + " docs/a.md   | 2 +-\n docs/bb.md  | 3 ++-\n 2 files changed, 3 insertions(+), 2 deletions(-)\n\n" + merge
	out, ok, _ := compressGitLog([]byte(in))
	want := "8de7732 feat: one\n  docs: a.md 2, bb.md 3\n  2 files changed, 3 insertions(+), 2 deletions(-)\nbbbbbbb Merge branch x\n"
	if !ok || string(out) != want {
		t.Fatalf("ok=%v got:\n%s\nwant:\n%s", ok, out, want)
	}
	if _, ok := parseGitLog(head + " a | 2 +-\n junk line\n"); ok {
		t.Fatal("stat block without summary accepted")
	}
}
