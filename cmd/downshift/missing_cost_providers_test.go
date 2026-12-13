// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import "testing"

func TestProvidersResultBytes(t *testing.T) {
	cases := []struct {
		harness string
		wantMin int
		wantMax int
	}{
		{"claude-code", providersEnvelopeBytes + 1, 64 << 10},
		{"no-such-harness", 0, 0},
	}
	for _, c := range cases {
		got := providersResultBytes(c.harness)
		if got < c.wantMin || got > c.wantMax {
			t.Errorf("%s: got %d, want in [%d,%d]", c.harness, got, c.wantMin, c.wantMax)
		}
	}
}
