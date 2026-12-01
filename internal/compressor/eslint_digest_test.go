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

var reDigestMore = regexp.MustCompile(`(?m)^… (\d+) more problems in (\d+) files$`)

// A long ESLint report has a stored digest: summary and fixable line first,
// the top rules and files, then problems in the lossless form (each with its
// line:col and message) within the budget, and a count of the rest. The
// shown plus the counted problems add up to the summary's total.
func TestEslintStoredDigest(t *testing.T) {
	in, err := os.ReadFile(filepath.Join("testdata", "corpus", "eslint_stylish_fixable.txt"))
	if err != nil {
		t.Fatal(err)
	}
	d, ok := compressor.StoredDigest(in, compressor.FormatEslint, "/work/proj")
	if !ok {
		t.Fatal("no digest for a 228-problem report")
	}
	out := string(d)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(d) > compressor.StoredDigestBudget+64 {
		t.Errorf("digest is %d bytes, budget %d", len(d), compressor.StoredDigestBudget)
	}
	for i, want := range []string{
		"✖ 228 problems (228 errors, 0 warnings)",
		"  57 errors and 0 warnings potentially fixable with the `--fix` option.",
		"top rules: no-unused-vars ×114, no-undef ×57, semi ×57",
		"top files: b10.js ×4, b11.js ×4, b12.js ×4, b13.js ×4, b14.js ×4",
		"b10.js",
		"1:5 error no-unused-vars 'x10' is assigned a value but never used",
	} {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
	lossless := string(compressor.CompressCommandOutput(in, compressor.FormatEslint, 1).Output)
	shown := 0
	for _, l := range lines[4 : len(lines)-1] {
		if !strings.Contains(lossless, l) {
			t.Errorf("shown line %q is not in the lossless rewrite", l)
		}
		if strings.Contains(l, " error ") || strings.Contains(l, " warning ") {
			shown += strings.Count(strings.Fields(l)[0], ",") + 1
		}
	}
	m := reDigestMore.FindStringSubmatch(lines[len(lines)-1])
	if m == nil {
		t.Fatalf("last line %q is not the count of the rest", lines[len(lines)-1])
	}
	if left, _ := strconv.Atoi(m[1]); shown+left != 228 || shown < 20 {
		t.Errorf("shown %d + left %d != 228 (or too few shown)", shown, left)
	}
}

// A report whose lossless rewrite fits the budget, another format, or text
// that is not a stylish report has no digest.
func TestEslintStoredDigestDeclines(t *testing.T) {
	small := "\n/work/proj/a.js\n  1:1  error  Missing semicolon  semi\n\n✖ 1 problem (1 error, 0 warnings)\n"
	for name, tc := range map[string]struct {
		in string
		f  compressor.Format
	}{
		"small":       {small, compressor.FormatEslint},
		"other":       {small, compressor.FormatRuff},
		"not stylish": {"Oops! Something went wrong! :(\n", compressor.FormatEslint},
	} {
		if _, ok := compressor.StoredDigest([]byte(tc.in), tc.f, ""); ok {
			t.Errorf("%s: digest offered", name)
		}
	}
}
