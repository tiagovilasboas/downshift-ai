// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

// A failed go build prints its errors on stderr; the wrapper drops the
// "# package" markers and prints every error line with no marker.
func TestCompactHeld_FailedGoBuildOnStderr(t *testing.T) {
	raw := "# example.com/app/beta\n" +
		"beta/beta.go:4:9: invalid operation: n + \"one\" (mismatched types int and untyped string)\n" +
		"# example.com/app/alpha\n" +
		"alpha/alpha.go:4:9: undefined: undefinedName\n"
	keep := func([]byte) (string, bool) { return "abc123def456", true }
	h := compactHeld([]string{"go", "build", "./..."}, []byte(raw), FamilyGoBuild, 1, true, keep, nil, false, balanceConfig{})
	want := "beta/beta.go:4:9: invalid operation: n + \"one\" (mismatched types int and untyped string)\n" +
		"alpha/alpha.go:4:9: undefined: undefinedName\n"
	if !h.compacted || string(h.out) != want {
		t.Fatalf("compacted=%v pass=%q\n got: %q\nwant: %q", h.compacted, h.passthrough, h.out, want)
	}
	if strings.Contains(string(h.out), "downshift") {
		t.Errorf("lossless rewrite must carry no marker: %q", h.out)
	}
}
