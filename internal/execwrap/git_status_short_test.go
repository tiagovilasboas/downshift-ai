// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"strings"
	"testing"
)

// A long-form detached-HEAD status is compacted to the short form and the raw
// bytes are stored for retrieval.
func TestCompactCapturedGitStatusLongFormToShort(t *testing.T) {
	raw := []byte("HEAD detached at 3357e60c\nUntracked files:\n  (use \"git add <file>...\" to include in what will be committed)\n\tscripts/bench-proof/testdata/\n\nnothing added to commit but untracked files present (use \"git add\" to track)\n")
	var stored [][]byte
	r := CompactCaptured([]string{"git", "status"}, FamilyGitStatus, raw, 0, memKeep(&stored), true, "")
	if !r.Compacted {
		t.Fatalf("not compacted: pass=%q detail=%q", r.Passthrough, r.Detail)
	}
	out := string(r.Output)
	if !strings.HasPrefix(out, "* HEAD detached at 3357e60c\n?? scripts/bench-proof/testdata/\n") {
		t.Errorf("unexpected output %q", out)
	}
	if len(stored) != 1 || !bytes.Equal(stored[0], raw) {
		t.Errorf("raw not stored byte-exact: %d stored", len(stored))
	}
	if len(r.Output) >= len(raw) {
		t.Errorf("output %d not shorter than %d", len(r.Output), len(raw))
	}
}
