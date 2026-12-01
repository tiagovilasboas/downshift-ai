// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

var (
	reGolangciDigestMore = regexp.MustCompile(`^… (\d+) more issues in (\d+) files$`)
	reGolangciDigestRow  = regexp.MustCompile(`^\d+(?::\d+)? [a-z0-9_-]+ `)
)

// A long golangci-lint report has a stored digest: the summary as printed,
// the top files, then issue rows in the lossless form (line:col, linter,
// message) within the budget, and a count of the rest. Shown plus counted
// issues add up to the total.
func TestGolangciLintStoredDigest(t *testing.T) {
	in, err := os.ReadFile(filepath.Join("testdata", "corpus", "golangci_lint_run_issues.txt"))
	if err != nil {
		t.Fatal(err)
	}
	d, ok := compressor.StoredDigest(in, compressor.FormatGolangciLint, "")
	if !ok {
		t.Fatal("no digest for a 40-issue report")
	}
	if len(d) > compressor.StoredDigestBudget+64 {
		t.Errorf("digest is %d bytes, budget %d", len(d), compressor.StoredDigestBudget)
	}
	lines := strings.Split(strings.TrimSuffix(string(d), "\n"), "\n")
	for i, want := range []string{
		"40 issues:",
		"* errcheck: 15",
		"* errorlint: 2",
		"* gosec: 2",
		"* ineffassign: 2",
		"* revive: 12",
		"* staticcheck: 2",
		"* unused: 5",
		"top files: store/store.go ×19, store/cache.go ×15, app/main.go ×6",
		"app/main.go",
		"1:1 revive package-comments: should have a package comment",
	} {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
	lossless := string(compressor.CompressCommandOutput(in, compressor.FormatGolangciLint, 1).Output)
	shown := 0
	for _, l := range lines[9 : len(lines)-1] {
		if !strings.Contains(lossless, l+"\n") {
			t.Errorf("shown line %q is not in the lossless rewrite", l)
		}
		if reGolangciDigestRow.MatchString(l) {
			shown++
		}
	}
	m := reGolangciDigestMore.FindStringSubmatch(lines[len(lines)-1])
	if m == nil {
		t.Fatalf("last line %q is not the count of the rest", lines[len(lines)-1])
	}
	if left, _ := strconv.Atoi(m[1]); shown+left != 40 || shown < 15 {
		t.Errorf("shown %d + left %d != 40 (or too few shown)", shown, left)
	}
}

// A v1 report has no summary: the digest counts the issues and ranks the
// linters itself. A cwd prefix leaves the paths.
func TestGolangciLintStoredDigestV1(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 60; i++ {
		b.WriteString("/work/proj/internal/store/db.go:" + strconv.Itoa(i) + ":2: Error return value of `rows.Close` is not checked (errcheck)\n\tdefer rows.Close()\n\t^\n")
	}
	b.WriteString("/work/proj/cmd/main.go:3:1: func `old` is unused (unused)\nfunc old() {}\n^\n")
	d, ok := compressor.StoredDigest([]byte(b.String()), compressor.FormatGolangciLint, "/work/proj")
	if !ok {
		t.Fatal("no digest")
	}
	lines := strings.Split(strings.TrimSuffix(string(d), "\n"), "\n")
	for i, want := range []string{
		"61 issues",
		"top linters: errcheck ×60, unused ×1",
		"top files: internal/store/db.go ×60, cmd/main.go ×1",
		"internal/store/db.go",
		"1:2 errcheck Error return value of `rows.Close` is not checked",
	} {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
	if m := reGolangciDigestMore.FindStringSubmatch(lines[len(lines)-1]); m == nil || m[2] != "2" {
		t.Errorf("last line %q: want the rest in 2 files", lines[len(lines)-1])
	}
}

// A report whose lossless rewrite fits the budget, or text that is not a
// report, has no digest.
func TestGolangciLintStoredDigestDeclines(t *testing.T) {
	small, err := os.ReadFile(filepath.Join("testdata", "corpus", "golangci_lint_run_one_pkg.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]string{
		"small":     string(small),
		"not a run": "level=error msg=\"Running error: context loading failed\"\n",
		"clean run": "0 issues.\n",
	} {
		if _, ok := compressor.StoredDigest([]byte(in), compressor.FormatGolangciLint, ""); ok {
			t.Errorf("%s: digest offered", name)
		}
	}
}
