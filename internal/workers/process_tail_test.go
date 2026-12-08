// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package workers

import "testing"

// The tail counts the bytes its bound removed, never their content.
func TestTailCountsDroppedBytes(t *testing.T) {
	cases := []struct {
		name          string
		writes        []int
		max           int
		dropped, kept int
	}{
		{"under the bound", []int{10}, 64, 0, 10},
		{"one write over", []int{100}, 64, 36, 64},
		{"several writes", []int{40, 40, 40}, 64, 56, 64},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tl := NewTail(c.max)
			for _, n := range c.writes {
				_, _ = tl.Write(make([]byte, n))
			}
			if tl.Dropped() != c.dropped || len(tl.String()) != c.kept {
				t.Fatalf("dropped %d kept %d, want %d and %d", tl.Dropped(), len(tl.String()), c.dropped, c.kept)
			}
		})
	}
}
