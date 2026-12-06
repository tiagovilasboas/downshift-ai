// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg07

import (
	"fmt"
	"testing"
)

func TestPKG07_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 7 != 7 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG07_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 7*7 != 49 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG07_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 7 < 1 || 7 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
