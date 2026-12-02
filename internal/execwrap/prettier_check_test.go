// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// prettier --check exits 1 and lists each path on stderr; the wrapper prints
// the bare paths and a count, with no marker.
func TestCompactHeld_PrettierCheckFailed(t *testing.T) {
	raw := "Checking formatting...\n[warn] src/part0.js\n[warn] src/part1.ts\n[warn] src/part2.js\n" +
		"[warn] Code style issues found in 3 files. Run Prettier with --write to fix.\n"
	keep := func([]byte) (string, bool) { return "abc123def456", true }
	argv := []string{"prettier", "--check", "."}
	if f := FamilyOf(argv); f != FamilyPrettier {
		t.Fatalf("family %q", f)
	}
	h := compactHeld(argv, []byte(raw), FamilyPrettier, 1, true, keep, nil, false, balanceConfig{})
	want := "src/part0.js\nsrc/part1.ts\nsrc/part2.js\nprettier: 3 files not formatted (--write fixes)\n"
	if !h.compacted || string(h.out) != want {
		t.Fatalf("compacted=%v pass=%q detail=%q\n got: %q\nwant: %q", h.compacted, h.passthrough, h.detail, h.out, want)
	}
}
