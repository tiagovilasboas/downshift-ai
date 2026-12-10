// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"os"
	"path/filepath"
	"testing"
)

// A projects directory that is a symlink (dotfiles kept elsewhere) is read
// like a real one: the walk starts at the resolved root.
func TestReadToolResultsFollowsASymlinkedRoot(t *testing.T) {
	real := t.TempDir()
	plain := "out\n" + marker(trID)
	writeResultTranscript(t, real, "p1", "a.jsonl", trBase, resultLine(t, "user", "t1", trBase, plain))
	link := filepath.Join(t.TempDir(), "projects")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable here: %v", err)
	}
	res := readToolResults(link, []string{trID}, testLimits)
	if !res.Readable || countFor(res, trID, len(plain)) != 1 {
		t.Fatalf("symlinked root not read: %+v", res)
	}
}

// A read that saw no transcript says why, so the shared check can report the
// harness unread instead of judging rows against nothing.
func TestReadToolResultsSaysWhyNothingWasRead(t *testing.T) {
	empty := t.TempDir()
	cases := map[string]struct {
		root, want string
	}{
		"missing root":  {filepath.Join(t.TempDir(), "absent"), "no transcript directory"},
		"no jsonl file": {empty, "no transcript files"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			res := readToolResults(tc.root, []string{trID}, testLimits)
			if res.Readable || res.UnreadReason != tc.want || len(res.Samples) != 0 {
				t.Fatalf("res = %+v, want unreadable with reason %q", res, tc.want)
			}
		})
	}
}
