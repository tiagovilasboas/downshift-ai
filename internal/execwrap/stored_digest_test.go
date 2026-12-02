// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bigEslintReport is a failed run with 60 files of three problems each, its
// paths under cwd.
func bigEslintReport(cwd string) []byte {
	var b strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "\n%s\n", filepath.Join(cwd, "src", fmt.Sprintf("m%02d.js", i)))
		fmt.Fprintf(&b, "  1:5   error  'x%02d' is assigned a value but never used  no-unused-vars\n", i)
		fmt.Fprintf(&b, "  1:23  error  'f%02d' is defined but never used           no-unused-vars\n", i)
		fmt.Fprintf(&b, "  1:37  error  'y%02d' is not defined                      no-undef\n", i)
	}
	b.WriteString("\n✖ 180 problems (180 errors, 0 warnings)\n\n")
	return []byte(b.String())
}

// With CCR on, a long ESLint run prints its digest and the retrieve marker,
// and the raw output is stored. With no store (CCR off) or on an anti-loop
// rerun of the failed command it prints the whole lossless rewrite, with no
// marker and nothing stored.
func TestCompactHeld_ESLintStoredDigest(t *testing.T) {
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	raw := bigEslintReport(cwd)
	argv := []string{"eslint", "."}
	var stored []byte
	keep := func(b []byte) (string, bool) { stored = b; return "abc123", true }

	h := compactHeld(argv, raw, FamilyESLint, 1, false, keep, nil, true, balanceConfig{})
	out := string(h.out)
	if !h.compacted || !h.folded || string(stored) != string(raw) {
		t.Fatalf("compacted=%v folded=%v stored=%d bytes", h.compacted, h.folded, len(stored))
	}
	for _, want := range []string{
		"✖ 180 problems (180 errors, 0 warnings)\ntop rules: no-unused-vars ×120, no-undef ×60\n",
		"top files: " + filepath.Join("src", "m00.js") + " ×3,",
		"\n" + filepath.Join("src", "m00.js") + "\n1:5 error no-unused-vars 'x00' is assigned a value but never used\n",
		" more problems in ",
		"downshift retrieve abc123]\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("digest lacks %q:\n%s", want, out)
		}
	}
	if len(out) > 2600 {
		t.Errorf("digest is %d bytes", len(out))
	}

	for name, tc := range map[string]struct {
		keep func([]byte) (string, bool)
		bal  balanceConfig
	}{
		"ccr off":         {nil, balanceConfig{}},
		"anti-loop rerun": {keep, balanceConfig{bypassFail: true}},
	} {
		stored = nil
		h := compactHeld(argv, raw, FamilyESLint, 1, false, tc.keep, nil, true, tc.bal)
		if !h.compacted || stored != nil || strings.Contains(string(h.out), "[downshift") ||
			!strings.Contains(string(h.out), "1:37 error no-undef 'y59' is not defined\n") {
			t.Errorf("%s: want the whole lossless rewrite, stored=%v:\n%s", name, stored != nil, h.out)
		}
	}
}

// A long one-line log has no lossless rewrite: with CCR on it prints its
// digest and the retrieve marker and stores the raw log; with no store it
// prints the raw log, as before.
func TestCompactHeld_OnelineLogStoredDigest(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 120; i++ {
		fmt.Fprintf(&b, "%07x commit subject %d\n", 0xabc000+i, i)
	}
	raw := []byte(b.String())
	argv := []string{"git", "log", "--oneline"}
	var stored []byte
	keep := func(d []byte) (string, bool) { stored = d; return "abc123", true }

	h := compactHeld(argv, raw, FamilyGitLog, 0, false, keep, nil, false, balanceConfig{})
	out := string(h.out)
	if !h.compacted || string(stored) != string(raw) || !strings.Contains(out, "\n... +110 more commits\n") ||
		!strings.Contains(out, "downshift retrieve abc123]") || len(out) > len(raw)/2 {
		t.Fatalf("compacted=%v stored=%d:\n%s", h.compacted, len(stored), out)
	}
	stored = nil
	h = compactHeld(argv, raw, FamilyGitLog, 0, false, nil, nil, false, balanceConfig{})
	if stored != nil || string(h.out) != string(raw) {
		t.Errorf("no store: want the raw log, got %d bytes", len(h.out))
	}
}
