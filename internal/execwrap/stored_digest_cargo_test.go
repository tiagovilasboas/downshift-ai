// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// With CCR on, a failed cargo clippy, build or check run with many errors
// prints its digest and the retrieve marker, and the raw output is stored.
// With no store (CCR off) or on an anti-loop rerun it prints the whole
// lossless rewrite, every error frame, with no marker and nothing stored.
func TestCompactHeld_CargoStoredDigest(t *testing.T) {
	up := "." + "." // the package directory's parent
	raw, err := os.ReadFile(filepath.Join(up, "compressor", "testdata", "corpus", "cargo_clippy_failed_deny.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		family Family
		argv   []string
	}{
		{FamilyCargoClippy, []string{"cargo", "clippy", "--", "-D", "warnings"}},
		{FamilyCargoCheck, []string{"cargo", "check"}},
		{FamilyCargoBuild, []string{"cargo", "build"}},
	} {
		t.Run(string(tc.family), func(t *testing.T) {
			var stored []byte
			keep := func(b []byte) (string, bool) { stored = b; return "abc123", true }
			h := compactHeld(tc.argv, raw, tc.family, 101, false, keep, nil, true, balanceConfig{})
			out := string(h.out)
			if !h.compacted || !h.folded || string(stored) != string(raw) {
				t.Fatalf("compacted=%v folded=%v stored=%d bytes", h.compacted, h.folded, len(stored))
			}
			for _, want := range []string{"cargo clippy: 37 errors, 0 warnings\ntop: ", "src/parse.rs:15:8 length comparison to zero\n", "downshift retrieve abc123]\n"} {
				if !strings.Contains(out, want) {
					t.Errorf("digest lacks %q:\n%s", want, out)
				}
			}
			if len(out) > 3300 {
				t.Errorf("digest is %d bytes", len(out))
			}
			for name, c := range map[string]struct {
				keep func([]byte) (string, bool)
				bal  balanceConfig
			}{
				"ccr off":         {nil, balanceConfig{}},
				"anti-loop rerun": {keep, balanceConfig{bypassFail: true}},
			} {
				stored = nil
				h := compactHeld(tc.argv, raw, tc.family, 101, false, c.keep, nil, true, c.bal)
				o := string(h.out)
				if !h.compacted || strings.Contains(o, "more errors") || strings.Count(o, "\nerror: ") != 38 ||
					!strings.Contains(o, "index.html#len_zero\n") {
					t.Errorf("%s: want the whole lossless rewrite, compacted=%v:\n%s", name, h.compacted, o)
				}
				if name == "ccr off" && stored != nil {
					t.Errorf("%s: stored the output", name)
				}
			}
		})
	}
}
