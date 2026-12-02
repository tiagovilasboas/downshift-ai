// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// du -sh over many sibling files: with CCR on the largest rows, the last row
// and a count print with the retrieve marker and the raw listing is stored;
// with no store nothing is stored and the output never grows.
func TestCompactHeld_DuManySiblings(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 120; i++ {
		fmt.Fprintf(&b, "4.0K\tfile_%03d.txt\n", i)
	}
	raw := []byte(b.String())
	argv := []string{"du", "-sh", "file_001.txt", "file_002.txt"}
	var stored []byte
	keep := func(d []byte) (string, bool) { stored = d; return "abc123", true }

	h := compactHeld(argv, raw, FamilyDu, 0, false, keep, nil, false, balanceConfig{})
	out := string(h.out)
	if !h.compacted || string(stored) != string(raw) || !strings.Contains(out, "… 94 more entries") ||
		!strings.Contains(out, "downshift retrieve abc123]") || len(out) > len(raw)/4 {
		t.Fatalf("compacted=%v stored=%d:\n%s", h.compacted, len(stored), out)
	}
	stored = nil
	h = compactHeld(argv, raw, FamilyDu, 0, false, nil, nil, false, balanceConfig{})
	if stored != nil || len(h.out) > len(raw) {
		t.Errorf("no store: stored=%d out=%d bytes", len(stored), len(h.out))
	}
}

// git branch -a with a few locals and many remote-only branches: with CCR on
// the digest keeps every local and ten remote names; with no store the
// lossless rewrite keeps every branch.
func TestCompactHeld_BranchAllRemoteOnly(t *testing.T) {
	var b strings.Builder
	b.WriteString("  chore/deps\n  feat/login-flow\n  fix/cache-expiry\n* main\n")
	b.WriteString("  remotes/origin/HEAD -> origin/main\n  remotes/origin/main\n")
	words := []string{"alpha", "beta", "gamma", "delta", "omega", "sigma", "kappa", "lambda", "theta", "zeta"}
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&b, "  remotes/origin/feat/%s-%s-%d\n", words[i%10], words[(i*7)%10], i)
	}
	raw := []byte(b.String())
	argv := []string{"git", "branch", "-a"}
	var stored []byte
	keep := func(d []byte) (string, bool) { stored = d; return "abc123", true }

	h := compactHeld(argv, raw, FamilyGitBranch, 0, false, keep, nil, false, balanceConfig{})
	out := string(h.out)
	if !h.compacted || string(stored) != string(raw) || !strings.Contains(out, "remote-only (60):") ||
		!strings.Contains(out, "  ... +50 more\n") || !strings.Contains(out, "downshift retrieve abc123]") || len(out) > len(raw)/4 {
		t.Fatalf("compacted=%v stored=%d:\n%s", h.compacted, len(stored), out)
	}
	for _, local := range []string{"  chore/deps\n", "  feat/login-flow\n", "  fix/cache-expiry\n", "* main\n"} {
		if !strings.Contains(out, local) {
			t.Errorf("digest lost local branch %q", local)
		}
	}
	stored = nil
	h = compactHeld(argv, raw, FamilyGitBranch, 0, false, nil, nil, false, balanceConfig{})
	if stored != nil || !h.compacted || len(h.out) >= len(raw) {
		t.Fatalf("no store: compacted=%v stored=%d out=%d", h.compacted, len(stored), len(h.out))
	}
	for i := 1; i <= 60; i++ {
		name := fmt.Sprintf("-%d\n", i)
		if !strings.Contains(string(h.out), name) {
			t.Fatalf("lossless rewrite lost branch %d:\n%s", i, h.out)
		}
	}
}

// bun pm ls in the project directory prints the header without the directory,
// with CCR on or off; every package stays.
func TestCompactHeld_BunPmLsHeaderCwd(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(cwd + " node_modules (6)\n├── @sc/one@1.0.0\n├── @sc/two@3.0.0\n├── alpha@1.0.0\n├── beta@2.1.0\n├── gamma@0.4.2\n└── delta@5.0.1\n")
	argv := []string{"bun", "pm", "ls"}
	keep := func(d []byte) (string, bool) { return "abc123", true }
	for name, k := range map[string]func([]byte) (string, bool){"ccr on": keep, "ccr off": nil} {
		h := compactHeld(argv, raw, FamilyBunPmLs, 0, false, k, nil, false, balanceConfig{})
		out := string(h.out)
		want := "node_modules (6)\n@sc/{one@1.0.0,two@3.0.0}\nalpha@1.0.0\nbeta@2.1.0\ngamma@0.4.2\ndelta@5.0.1\n"
		if !h.compacted || out != want {
			t.Errorf("%s: compacted=%v:\n%s", name, h.compacted, out)
		}
	}
}
