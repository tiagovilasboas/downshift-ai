// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

func oneline(n int, graph bool) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		p := ""
		if graph {
			p = "* "
		}
		fmt.Fprintf(&b, "%s%07x subject number %d of the history\n", p, 0xabc000+i, i)
	}
	return b.String()
}

func TestStoredDigestOnelineLog(t *testing.T) {
	long := fmt.Sprintf("%07x %s\n", 1, strings.Repeat("w", 120))
	cases := []struct {
		name  string
		in    string
		ok    bool
		wants []string
	}{
		{"short log prints whole", oneline(40, false), false, nil},
		{"long log keeps the recent window", oneline(100, false), true,
			[]string{"abc000 subject number 0 of the history\n", "abc027 subject number 39", "... +60 more commits\n"}},
		{"graph log", oneline(100, true), true, []string{"* 0abc000 subject number 0", "... +60 more commits\n"}},
		{"graph rail lines do not count", oneline(40, true) + "|\\\n|/\n", false, nil},
		{"default format is not one line", "commit " + strings.Repeat("a", 40) + "\nAuthor: x\n", false, nil},
		{"long subject is cut", long + oneline(60, false), true, []string{"0000001 " + strings.Repeat("w", 69) + "...\n"}},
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
	}
}

// The digest is a prefix of the log: every kept line is the raw line (cut only
// past 80 runes), in order, and the omitted count adds up.
func TestStoredDigestOnelineLogInvariant(t *testing.T) {
	in := oneline(100, false)
	d, ok := compressor.StoredDigest([]byte(in), compressor.FormatGitLog, "")
	if !ok {
		t.Fatal("no digest")
	}
	got := strings.Split(strings.TrimSuffix(string(d), "\n"), "\n")
	raw := strings.Split(strings.TrimSuffix(in, "\n"), "\n")
	kept := len(got) - 1
	for i := 0; i < kept; i++ {
		if got[i] != raw[i] {
			t.Fatalf("line %d: %q != %q", i, got[i], raw[i])
		}
	}
	if want := fmt.Sprintf("... +%d more commits", len(raw)-kept); got[kept] != want {
		t.Errorf("footer %q, want %q", got[kept], want)
	}
}

func branchListing(locals, remoteOnly int) string {
	var b strings.Builder
	b.WriteString("* main\n")
	for i := 0; i < locals; i++ {
		fmt.Fprintf(&b, "  feat/local-%02d\n", i)
	}
	b.WriteString("  remotes/origin/HEAD -> origin/main\n  remotes/origin/main\n  remotes/origin/feat/local-00\n")
	for i := 0; i < remoteOnly; i++ {
		fmt.Fprintf(&b, "  remotes/origin/ci/remote-%02d\n", i)
	}
	return b.String()
}

func TestStoredDigestBranchList(t *testing.T) {
	d, ok := compressor.StoredDigest([]byte(branchListing(30, 25)), compressor.FormatGitBranch, "")
	if !ok {
		t.Fatal("no digest")
	}
	out := string(d)
	// Every local branch survives, in order; remote twins and the HEAD alias go.
	names := []string{"* main"}
	for i := 0; i < 30; i++ {
		names = append(names, fmt.Sprintf("  feat/local-%02d", i))
	}
	prev := -1
	for _, name := range names {
		i := strings.Index(out, name+"\n")
		if i <= prev {
			t.Fatalf("%q missing or out of order:\n%s", name, out)
		}
		prev = i
	}
	for _, want := range []string{"remote-only (25):\n  ci/remote-00\n", "  ci/remote-05\n", "  ... +19 more\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("digest lacks %q:\n%s", want, out)
		}
	}
	for _, not := range []string{"HEAD ->", "remotes/", "ci/remote-10"} {
		if strings.Contains(out, not) {
			t.Errorf("digest has %q:\n%s", not, out)
		}
	}
	for name, in := range map[string]string{
		"short":        branchListing(5, 5),
		"local only":   strings.Repeat("  a\n", 60),
		"verbose":      strings.Repeat("  a  1a2b3c4 subject\n", 60) + "  remotes/origin/a 1a2b3c4 s\n",
		"unknown line": branchListing(40, 5) + "fatal: x\n",
	} {
		if _, ok := compressor.StoredDigest([]byte(in), compressor.FormatGitBranch, ""); ok {
			t.Errorf("%s: want no digest", name)
		}
	}
}
