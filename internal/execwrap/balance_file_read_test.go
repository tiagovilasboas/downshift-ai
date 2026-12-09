// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func proseFile(lines int) []byte {
	var b bytes.Buffer
	for i := 0; i < lines; i++ {
		fmt.Fprintf(&b, "line %d of the notes document, written in plain prose\n", i)
	}
	return b.Bytes()
}

// A large file read (and git show REV:path, already cut by the diff cut before
// this family joined) is cut with loss only when CCR stored the raw text.
func TestBalanceCutsLargeFileReadWhenStored(t *testing.T) {
	big, small := proseFile(3000), proseFile(20)
	cases := []struct {
		name    string
		argv    []string
		family  Family
		data    []byte
		store   bool
		wantCut bool
	}{
		{"cat stored", []string{"cat", "notes.md"}, FamilyFileRead, big, true, true},
		{"sed stored", []string{"sed", "-n", "1,3000p", "notes.md"}, FamilyFileRead, big, true, true},
		{"cat not stored", []string{"cat", "notes.md"}, FamilyFileRead, big, false, false},
		{"small stored", []string{"cat", "notes.md"}, FamilyFileRead, small, true, false},
		{"git show rev:path stored", []string{"git", "show", "HEAD:notes.md"}, FamilyGitShow, big, true, true},
	}
	for _, c := range cases {
		var stored []byte
		var keep func([]byte) (string, bool)
		if c.store {
			keep = func(r []byte) (string, bool) { stored = r; return "0123456789ab", true }
		}
		h := compactHeld(c.argv, c.data, c.family, 0, false, keep, nil, true, balanceConfig{})
		out := string(h.out)
		if !c.wantCut {
			if !bytes.Equal(h.out, c.data) {
				t.Errorf("%s: output changed (%d of %d bytes)", c.name, len(h.out), len(c.data))
			}
			continue
		}
		if !h.folded || len(h.out) >= len(c.data)/2 || !bytes.Equal(stored, c.data) {
			t.Errorf("%s: folded=%v %d of %d bytes, raw stored=%v", c.name, h.folded, len(h.out), len(c.data), bytes.Equal(stored, c.data))
		}
		wants := []string{"line 0 of", "line 2999 of", "downshift retrieve 0123456789ab]"}
		if c.family == FamilyFileRead {
			wants = append(wants, " lines cut")
		}
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Errorf("%s: missing %q", c.name, want)
			}
		}
		if strings.Contains(out, "line 1500 of") {
			t.Errorf("%s: the middle was kept", c.name)
		}
	}
}

// The exit code of a cut file read is the command's own.
func TestBalanceFileReadKeepsExitCode(t *testing.T) {
	keep := func([]byte) (string, bool) { return "0123456789ab", true }
	raw := proseFile(3000)
	for _, code := range []int{0, 1} {
		h := compactHeld([]string{"cat", "notes.md"}, raw, FamilyFileRead, code, false, keep, nil, true, balanceConfig{})
		if code == 0 && !h.folded {
			t.Errorf("exit 0: not cut")
		}
		if code != 0 && h.folded && h.detail == DetailFallbackCut {
			t.Errorf("exit %d: a failed file read took the fallback cut", code)
		}
	}
}
