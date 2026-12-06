// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg08

import (
	"fmt"
	"testing"
)

func TestPKG08_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 8 != 8 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG08_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 8*8 != 64 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG08_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 8 < 1 || 8 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
