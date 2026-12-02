// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestPreCommitRunIsItsOwnFamily(t *testing.T) {
	for _, argv := range [][]string{
		{"pre-commit", "run"},
		{"pre-commit", "run", "--all-files"},
		{"pre-commit", "run", "shellcheck", "--files", "a.sh"},
	} {
		if got := FamilyOf(argv); got != FamilyPreCommit {
			t.Errorf("%v: family %q, want %q", argv, got, FamilyPreCommit)
		}
	}
	for _, argv := range [][]string{
		{"pre-commit", "install"},
		{"pre-commit", "autoupdate"},
		{"pre-commit"},
	} {
		if got := FamilyOf(argv); got == FamilyPreCommit {
			t.Errorf("%v: classified as pre-commit", argv)
		}
	}
	if f := commandFormats[FamilyPreCommit]; f == "" {
		t.Error("pre-commit has no command format")
	}
}
