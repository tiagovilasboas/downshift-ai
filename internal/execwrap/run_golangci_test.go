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

// golangciReport is a v2 text report with n issues per file in files files,
// its paths under dir (absolute, as golangci-lint prints them on a path
// argument outside the module root).
func golangciReport(dir string, files, n int) []byte {
	var b strings.Builder
	for f := 0; f < files; f++ {
		p := filepath.Join(dir, "store", fmt.Sprintf("s%02d.go", f))
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "%s:%d:8: Error return value of `s%02d.Load` is not checked (errcheck)\n\ts%02d.Load()\n\t       ^\n", p, i*10, f, f)
		}
	}
	fmt.Fprintf(&b, "%d issues:\n* errcheck: %d\n", files*n, files*n)
	return []byte(b.String())
}

// golangci-lint exits 1 whenever it reports an issue. That run compacts now,
// with no marker (the rewrite is lossless) and paths relative to the
// directory the agent runs in. One that wrote to stderr stays raw.
func TestCompactOutput_GolangciLintExitOne(t *testing.T) {
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	argv := []string{"golangci-lint", "run", "./..."}
	if FamilyOf(argv) != FamilyGolangciLint {
		t.Fatalf("FamilyOf(%q) = %q", argv, FamilyOf(argv))
	}
	raw := golangciReport(cwd, 1, 2)
	want := filepath.Join("store", "s00.go") + "\n" +
		"10:8 errcheck Error return value of `s00.Load` is not checked\n  s00.Load()\n         ^\n" +
		"20:8 errcheck Error return value of `s00.Load` is not checked\n  s00.Load()\n         ^\n" +
		"\n2 issues:\n* errcheck: 2\n"
	out, reason, detail := compactOutputFor(argv, 1, raw, FamilyGolangciLint, false)
	if reason != "" || string(out) != want {
		t.Fatalf("reason=%q detail=%q\ngot:\n%s\nwant:\n%s", reason, detail, out, want)
	}
	if out, reason, _ := compactOutputFor(argv, 1, raw, FamilyGolangciLint, true); reason != PassthroughNonZeroExit || string(out) != string(raw) {
		t.Errorf("stderr run: reason=%q", reason)
	}
	crash := []byte("level=error msg=\"Running error: context loading failed\"\n")
	if out, reason, _ := compactOutputFor(argv, 3, crash, FamilyGolangciLint, false); reason != PassthroughNonZeroExit || string(out) != string(crash) {
		t.Errorf("crash: reason=%q", reason)
	}
}

// With CCR on, a long run prints its digest and the retrieve marker, and the
// raw output is stored. With no store (CCR off) or on an anti-loop rerun it
// prints the whole lossless rewrite, with no marker and nothing stored.
func TestCompactHeld_GolangciLintStoredDigest(t *testing.T) {
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	raw := golangciReport(cwd, 20, 3)
	argv := []string{"golangci-lint", "run"}
	var stored []byte
	keep := func(b []byte) (string, bool) { stored = b; return "abc123", true }

	h := compactHeld(argv, raw, FamilyGolangciLint, 1, false, keep, nil, true, balanceConfig{})
	out := string(h.out)
	if !h.compacted || !h.folded || string(stored) != string(raw) {
		t.Fatalf("compacted=%v folded=%v stored=%d bytes", h.compacted, h.folded, len(stored))
	}
	for _, want := range []string{
		"60 issues:\n* errcheck: 60\ntop files: " + filepath.Join("store", "s00.go") + " ×3,",
		"\n" + filepath.Join("store", "s00.go") + "\n10:8 errcheck Error return value of `s00.Load` is not checked\n",
		" more issues in ",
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
		h := compactHeld(argv, raw, FamilyGolangciLint, 1, false, tc.keep, nil, true, tc.bal)
		if !h.compacted || stored != nil || strings.Contains(string(h.out), "[downshift") ||
			!strings.Contains(string(h.out), "30:8 errcheck Error return value of `s19.Load` is not checked\n") {
			t.Errorf("%s: want the whole lossless rewrite, stored=%v:\n%s", name, stored != nil, h.out)
		}
	}
}
