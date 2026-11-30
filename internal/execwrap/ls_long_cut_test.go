// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"strings"
	"testing"
)

// bigLongListing is an `ls -la` of n files whose raw size passes the balanced
// threshold; row 150 carries a danger word.
func bigLongListing(n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "total %d\n", n*8)
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("module_file_%03d.go", i)
		if i == 150 {
			name = "fatal_error.log"
		}
		fmt.Fprintf(&b, "-rw-r--r--@  1 devuser  staff  %5d Nov 30 18:%02d %s\n", 100+i*7, i%60, name)
	}
	return b.String()
}

// A large `ls -la` is condensed to size and name first, and the balanced cut
// then reads those rows: head and tail rows, the danger row, a cut marker, and
// the raw listing stored whole.
func TestLsLongLargeListingCondensedThenCut(t *testing.T) {
	in := bigLongListing(300)
	if len(in) <= BalanceThreshold {
		t.Fatalf("fixture too small: %d", len(in))
	}
	cases := []struct {
		name, command string
		has, hasNot   []string
	}{
		{"ls -la", "ls -la dir", []string{"100 module_file_000.go", "lines cut", "devuser  staff   1150 Nov 30 18:30 fatal_error.log", "retrieve"}, []string{"18:00 module_file_000", "1157 Nov"}},
		{"ls -lat time sorted keeps columns", "ls -lat dir", nil, []string{"100 module_file_000.go"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stored []byte
			keep := func(raw []byte) (string, bool) { stored = append([]byte(nil), raw...); return "0123456789ab", true }
			family, argv := SimpleFamily(c.command)
			res := CompactCapturedShaped(argv, family, []byte(in), 0, keep, true, 0, "", ShapesFor(c.command, []byte(in)))
			out := string(res.Output)
			for _, h := range c.has {
				if !strings.Contains(out, h) {
					t.Errorf("missing %q in\n%s", h, out)
				}
			}
			for _, h := range c.hasNot {
				if strings.Contains(out, h) {
					t.Errorf("kept %q in\n%s", h, out)
				}
			}
			if c.has != nil {
				if string(stored) != in {
					t.Errorf("original not stored byte-exact (%d bytes)", len(stored))
				}
				if len(out) > 2500 {
					t.Errorf("cut left %d bytes", len(out))
				}
			}
		})
	}
}
