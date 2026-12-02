// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestShellcheckIsItsOwnFamily(t *testing.T) {
	for _, argv := range [][]string{{"shellcheck", "a.sh"}, {"shellcheck", "-x", "a.sh", "b.sh"}} {
		if got := FamilyOf(argv); got != FamilyShellcheck {
			t.Errorf("%v: family %q, want %q", argv, got, FamilyShellcheck)
		}
	}
	if commandFormats[FamilyShellcheck] == "" {
		t.Error("shellcheck has no command format")
	}
}
