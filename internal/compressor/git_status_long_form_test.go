// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"bytes"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

func TestCompress_GitStatus_LongFormToShort(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string // empty: output must stay unchanged
	}{
		{"detached untracked",
			"HEAD detached at 3357e60c\nUntracked files:\n  (use \"git add <file>...\" to include in what will be committed)\n\tscripts/bench-proof/testdata/\n\nnothing added to commit but untracked files present (use \"git add\" to track)\n",
			"* HEAD detached at 3357e60c\n?? scripts/bench-proof/testdata/\n"},
		{"all sections and rename",
			"On branch main\nYour branch is ahead of 'origin/main' by 2 commits.\n\nChanges to be committed:\n  (use \"git restore --staged <file>...\" to unstage)\n\tnew file:   n.txt\n\tdeleted:    d.txt\n\trenamed:    e.txt -> e2.txt\n\tmodified:   b.txt\n\nChanges not staged for commit:\n  (use \"git add <file>...\" to update what will be committed)\n  (use \"git restore <file>...\" to discard changes in working directory)\n\tmodified:   a.txt\n\tmodified:   b.txt\n\nUntracked files:\n  (use \"git add <file>...\" to include in what will be committed)\n\tnew/\n",
			"* main...origin/main [ahead 2]\nA  n.txt\nD  d.txt\nR  e.txt -> e2.txt\nMM b.txt\n M a.txt\n?? new/\n"},
		{"behind",
			"On branch main\nYour branch is behind 'origin/main' by 3 commits, and can be fast-forwarded.\n  (use \"git pull\" to update your local branch)\n\nChanges not staged for commit:\n  (use \"git add <file>...\" to update what will be committed)\n\tmodified:   some/long/path/to/a/file.go\n\nno changes added to commit (use \"git add\" and/or \"git commit -a\")\n",
			"* main...origin/main [behind 3]\n M some/long/path/to/a/file.go\n"},
		{"unmerged with notice",
			"On branch main\nYou have unmerged paths.\n  (fix conflicts and run \"git commit\")\n  (use \"git merge --abort\" to abort the merge)\n\nUnmerged paths:\n  (use \"git add <file>...\" to mark resolution)\n\tboth modified:   a.go\n\tdeleted by them: b.go\n\nno changes added to commit (use \"git add\" and/or \"git commit -a\")\n",
			"* main\nYou have unmerged paths.\nUU a.go\nUD b.go\n"},
		{"rebase notice kept",
			"On branch main\nYou are currently rebasing branch 'x' on 'abc'.\n  (all conflicts fixed: run \"git rebase --continue\")\n\nChanges to be committed:\n  (use \"git restore --staged <file>...\" to unstage)\n\tmodified:   some/long/path/to/a/file.go\n",
			"* main\nYou are currently rebasing branch 'x' on 'abc'.\nM  some/long/path/to/a/file.go\n"},
		{"unknown line",
			"On branch main\nChanges not staged for commit:\n  (use \"git add <file>...\" to update what will be committed)\n\tmodified:   some/long/path/to/a/file.go\n\nSomething new git prints\n", ""},
		{"localized",
			"Sur la branche main\nModifications non indexées :\n\tmodifié :         fichier.go\n", ""},
		{"rebase todo list stays raw",
			"interactive rebase in progress; onto abc\nLast command done (1 command done):\n   pick def msg\nChanges to be committed:\n\tmodified:   a.go\n", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := []byte(tc.in)
			res := compressor.CompressExit(in, compressor.ModeSafe, 0)
			if tc.want == "" {
				if res.Applied || !bytes.Equal(res.Output, in) {
					t.Fatalf("must stay unchanged, got %q", res.Output)
				}
				return
			}
			if !res.Applied || string(res.Output) != tc.want {
				t.Fatalf("applied=%v (%s)\ngot  %q\nwant %q", res.Applied, res.Reason, res.Output, tc.want)
			}
		})
	}
}

func TestCompress_GitStatus_LargeKeepsConflicts(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("On branch main\nYou have unmerged paths.\n\nUnmerged paths:\n\tboth modified:   c1.go\n\tboth added:      c2.go\n\nUntracked files:\n")
	for i := 0; i < 40; i++ {
		b.WriteString("\tuntracked/file_long_name_")
		b.WriteByte(byte('a' + i%26))
		b.WriteByte(byte('a' + i/26))
		b.WriteString(".txt\n")
	}
	res := compressor.CompressExit(b.Bytes(), compressor.ModeSafe, 0)
	if !res.Applied {
		t.Fatalf("not applied: %s", res.Reason)
	}
	for _, want := range []string{"You have unmerged paths.", "UU c1.go", "AA c2.go", "Untracked (40)"} {
		if !bytes.Contains(res.Output, []byte(want)) {
			t.Errorf("missing %q in %s", want, res.Output)
		}
	}
}
