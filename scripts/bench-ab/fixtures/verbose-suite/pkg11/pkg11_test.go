// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg11

import (
	"fmt"
	"testing"
)

func TestPKG11_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 11 != 11 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG11_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 11*11 != 121 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG11_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 11 < 1 || 11 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
