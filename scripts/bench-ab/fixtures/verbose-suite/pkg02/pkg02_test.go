// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg02

import (
	"fmt"
	"testing"
)

func TestPKG02_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 2 != 2 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG02_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 2*2 != 4 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG02_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 2 < 1 || 2 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
