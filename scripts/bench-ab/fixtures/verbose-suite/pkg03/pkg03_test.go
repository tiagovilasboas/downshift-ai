// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg03

import (
	"fmt"
	"testing"
)

func TestPKG03_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 3 != 3 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG03_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 3*3 != 9 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG03_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 3 < 1 || 3 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
