// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

func TestTreePlainForm(t *testing.T) {
	for _, tc := range []struct {
		argv []string
		want bool
	}{
		{[]string{"tree"}, true},
		{[]string{"tree", "src"}, true},
		{[]string{"tree", "-a", "-L", "2", "--dirsfirst", "-I", "node_modules", "."}, true},
		{[]string{"tree", "-o", "out.txt"}, false},
		{[]string{"tree", "-J"}, false},
		{[]string{"tree", "-H", "."}, false},
		{[]string{"tree", "-f"}, false},
		{[]string{"tree", "-L"}, false},
		{[]string{"tree", "-L", "0"}, false},
		{[]string{"tree", "a", "b"}, false},
		{[]string{"tree", "--fromfile", "list"}, false},
	} {
		if got := listingFamily(tc.argv) == FamilyTree; got != tc.want {
			t.Errorf("%v: family tree = %v, want %v", tc.argv, got, tc.want)
		}
		if tc.want && !ReadOnly(strings.Join(tc.argv, " ")) {
			t.Errorf("%v: not read-only", tc.argv)
		}
	}
}
