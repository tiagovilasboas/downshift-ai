// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// A branch list digest starts at 20 lines: a few locals and many remote-only
// branches print the locals and ten remote names, whatever the name shapes.
func TestStoredDigestBranchListMinimum(t *testing.T) {
	for _, c := range []struct {
		lines int
		ok    bool
	}{{19, false}, {20, true}, {66, true}} {
		var b strings.Builder
		b.WriteString("  chore/deps\n* main\n  remotes/origin/HEAD -> origin/main\n  remotes/origin/main\n")
		for i := 4; i < c.lines; i++ {
			fmt.Fprintf(&b, "  remotes/origin/%s/topic-%d-%s\n", []string{"feat", "fix", "docs"}[i%3], i, strings.Repeat("x", i%7))
		}
		d, ok := compressor.StoredDigest([]byte(b.String()), compressor.FormatGitBranch, "")
		if ok != c.ok {
			t.Fatalf("%d lines: digest = %v, want %v", c.lines, ok, c.ok)
		}
		if ok && (!strings.Contains(string(d), "  chore/deps\n* main\n") || !strings.Contains(string(d), "remote-only (")) {
			t.Errorf("%d lines: locals or remote-only count missing:\n%s", c.lines, d)
		}
	}
}

// A detached HEAD prints as "* (HEAD detached at <sha>)": the digest keeps that
// line as the current one and still lists every local branch. A "(...)" line
// that is not current keeps the listing out of the digest.
func TestStoredDigestBranchListDetachedHead(t *testing.T) {
	var b strings.Builder
	b.WriteString("* (HEAD detached at 3357e60c)\n  feat/topic\n  remotes/origin/HEAD -> origin/main\n")
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "  remotes/origin/feat/topic-%02d\n", i)
	}
	d, ok := compressor.StoredDigest([]byte(b.String()), compressor.FormatGitBranch, "")
	if !ok {
		t.Fatal("detached HEAD listing: no digest")
	}
	if !strings.HasPrefix(string(d), "* (HEAD detached at 3357e60c)\n  feat/topic\n") || !strings.Contains(string(d), "remote-only (40):") {
		t.Errorf("detached HEAD digest:\n%s", d)
	}
	notCurrent := strings.Replace(b.String(), "* (HEAD", "  (HEAD", 1)
	if _, ok := compressor.StoredDigest([]byte(notCurrent), compressor.FormatGitBranch, ""); ok {
		t.Error("a (...) line that is not current must keep the raw listing")
	}
}
