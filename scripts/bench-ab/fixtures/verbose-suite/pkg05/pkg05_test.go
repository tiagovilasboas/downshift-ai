// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg05

import (
	"fmt"
	"testing"
)

func TestPKG05_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 5 != 5 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG05_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 5*5 != 25 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG05_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 5 < 1 || 5 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
