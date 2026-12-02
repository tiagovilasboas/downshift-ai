// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// pip list and uv pip list print the same table; both lose only the padding,
// the header and the dashes, with no marker.
func TestCompactHeld_PipList(t *testing.T) {
	raw := "Package            Version\n------------------ ---------\ncertifi            2024.8.30\ncharset-normalizer 3.4.0\nrequests           2.32.3\n"
	want := "certifi 2024.8.30\ncharset-normalizer 3.4.0\nrequests 2.32.3\n"
	keep := func([]byte) (string, bool) { return "abc123def456", true }
	for _, argv := range [][]string{{"pip", "list"}, {"uv", "pip", "list"}} {
		f := FamilyOf(argv)
		if f != FamilyPipList {
			t.Fatalf("%v: family %q", argv, f)
		}
		h := compactHeld(argv, []byte(raw), f, 0, false, keep, nil, false, balanceConfig{})
		if !h.compacted || string(h.out) != want {
			t.Errorf("%v: compacted=%v pass=%q\n got: %q\nwant: %q", argv, h.compacted, h.passthrough, h.out, want)
		}
	}
}
