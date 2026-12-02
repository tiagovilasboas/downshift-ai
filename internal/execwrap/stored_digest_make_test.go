// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"strings"
	"testing"
)

// A successful make run with CCR on prints its problem lines, the last line
// and the retrieve marker; the raw output is stored. A failed run, a run with
// no store and an anti-loop rerun keep the usual rewrite.
func TestCompactHeld_MakeSuccessDigest(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "echo building unit %02d of the generated project\nbuilding unit %02d of the generated project\n", i, i)
	}
	clean := []byte(b.String())
	warned := []byte(strings.Replace(b.String(), "echo building unit 30 of", "a.c:3: warning: unused x\necho building unit 30 of", 1))
	argv := []string{"make"}
	for _, tc := range []struct {
		name   string
		raw    []byte
		exit   int
		keep   bool
		digest bool
		want   []string
	}{
		{"clean", clean, 0, true, true, []string{"make ok, 119 lines cut\nbuilding unit 59 of the generated project\n", "downshift retrieve abc123]"}},
		{"warning kept", warned, 0, true, true, []string{"a.c:3: warning: unused x\n", "building unit 59"}},
		{"failed run", clean, 2, true, false, nil},
		{"no store", clean, 0, false, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stored []byte
			var keep func([]byte) (string, bool)
			if tc.keep {
				keep = func(r []byte) (string, bool) { stored = r; return "abc123", true }
			}
			h := compactHeld(argv, tc.raw, FamilyMake, tc.exit, false, keep, nil, true, balanceConfig{})
			out := string(h.out)
			if got := strings.HasPrefix(out, "make ok, "); got != tc.digest {
				t.Fatalf("digest = %v, want %v:\n%s", got, tc.digest, out)
			}
			if tc.digest && string(stored) != string(tc.raw) {
				t.Errorf("raw output not stored")
			}
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("lacks %q:\n%s", w, out)
				}
			}
			if tc.digest && len(out) > 200 {
				t.Errorf("digest is %d bytes", len(out))
			}
		})
	}
}
