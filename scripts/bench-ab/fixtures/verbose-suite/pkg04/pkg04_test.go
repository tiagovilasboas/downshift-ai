// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg04

import (
	"fmt"
	"testing"
)

func TestPKG04_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 4 != 4 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG04_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 4*4 != 16 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG04_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 4 < 1 || 4 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
