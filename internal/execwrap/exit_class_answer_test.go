// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"testing"
	"time"
)

// diff exits 1 when the files differ: the log must not count it as failing.
func TestEventExitClassOfADiffThatFoundDifferences(t *testing.T) {
	for _, c := range []struct {
		family Family
		code   int
		want   string
	}{
		{FamilyDiff, 1, ExitClassZero},
		{FamilyDiff, 2, ExitClassNonZero},
		{FamilyGoTest, 1, ExitClassNonZero},
	} {
		r := Result{Family: c.family, ExitCode: c.code, ExitClass: ExitClassNonZero}
		if got := EventFrom(r, time.Now()).ExitClass; got != c.want {
			t.Errorf("%s exit %d = %q, want %q", c.family, c.code, got, c.want)
		}
	}
}
