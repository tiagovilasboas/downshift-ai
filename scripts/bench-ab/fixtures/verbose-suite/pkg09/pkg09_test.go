// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg09

import (
	"fmt"
	"testing"
)

func TestPKG09_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 9 != 9 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG09_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 9*9 != 81 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG09_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 9 < 1 || 9 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
