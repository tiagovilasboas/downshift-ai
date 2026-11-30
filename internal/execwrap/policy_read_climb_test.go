// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// A relative operand that climbs with ".." into a dev, proc or sys tree may be
// /dev/zero from a shallow directory: never wrapped, glob or not.
func TestRelativeClimbIntoSpecialTreeStaysUnwrapped(t *testing.T) {
	refused := []string{
		"wc -l ../../../../dev/zero",
		"wc -l ../../../../dev/z*",
		"cat ../../../../dev/zero",
		"head -5 ../../proc/self/environ",
		"wc -c ../sys/kernel/x",
		`cat ..\..\dev\zero`,
	}
	for _, cmd := range refused {
		if d := DecideFor(cmd, "/usr/local/bin/downshift", true); d.Rewrite {
			t.Errorf("%q was rewritten to %q", cmd, d.Command)
		}
	}
	kept := []string{
		"wc -l file_*.txt",
		"cat ../go.mod",
		"wc -l internal/dev/notes.txt",
		"cat ../src/devices.go",
	}
	for _, cmd := range kept {
		if d := DecideFor(cmd, "/usr/local/bin/downshift", true); !d.Rewrite {
			t.Errorf("%q was not rewritten (reason %v)", cmd, d.Reason)
		}
	}
}
