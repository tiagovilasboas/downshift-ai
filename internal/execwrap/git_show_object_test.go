// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestShowsObject(t *testing.T) {
	for _, c := range []struct {
		cmd  string
		want bool
	}{
		{"git show HEAD:README.md", true},
		{"git show origin/main:a/b.go", true},
		{"git show :a.go", true},
		{"git show --no-color HEAD:a.go HEAD:b.go", true},
		{"git -C repo show HEAD:a.go", true},
		{"git show HEAD", false},
		{"git show", false},
		{"git show HEAD HEAD:a.go", false}, // a commit's patch is printed too
		{"git show HEAD -- a:b.go", false},
		{"git show :/fix", false},
		{"git show HEAD:", false},
		{"git diff HEAD:a.go HEAD:b.go", false},
	} {
		family := FamilyGitShow
		if strings.HasPrefix(c.cmd, "git diff") {
			family = FamilyGitDiff
		}
		if got := showsObject(family, strings.Fields(c.cmd)); got != c.want {
			t.Errorf("showsObject(%q) = %v, want %v", c.cmd, got, c.want)
		}
	}
}

// A stored file over the balanced threshold is cut like a cat of it, also when
// its text holds failure words; before, the diff cut kept every line.
func TestGitShowObjectIsCutAsFileRead(t *testing.T) {
	var b strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&b, "line %d returns an error when the token is bad\n", i)
	}
	raw := []byte(b.String())
	var stored []byte
	keep := func(p []byte) (string, bool) { stored = bytes.Clone(p); return "0123456789ab", true }
	run := func(data []byte, argv string, keep func([]byte) (string, bool)) held {
		return compactHeld(strings.Fields(argv), data, FamilyGitShow, 0, false, keep, nil, true, balanceConfig{})
	}
	h := run(raw, "git show HEAD:a.go", keep)
	out := string(h.out)
	if !h.folded || len(out) > len(raw)/4 || !bytes.Equal(stored, raw) {
		t.Fatalf("folded=%v, %d of %d bytes, raw stored=%v", h.folded, len(out), len(raw), bytes.Equal(stored, raw))
	}
	for _, want := range []string{"line 0 returns", "line 1999 returns", "downshift retrieve 0123456789ab]"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	if small := raw[:8<<10]; !bytes.Equal(run(small, "git show HEAD:a.go", keep).out, small) {
		t.Error("a file under the threshold was cut")
	}
	if !bytes.Equal(run(raw, "git show HEAD:a.go", nil).out, raw) {
		t.Error("cut with no store to retrieve it from")
	}
	patch := append([]byte("diff --git a/a b/a\n--- a/a\n+++ b/a\n@@ -1,1 +1,1 @@\n-a\n+b\n"), raw...)
	if out := run(patch, "git show HEAD:a.go", keep).out; !bytes.Contains(out, []byte("\n@@ -1,1 +1,1 @@\n-a\n+b\n")) {
		t.Error("a patch printed before the file lost its hunk")
	}
}
