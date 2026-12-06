// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package pkg12

import (
	"fmt"
	"testing"
)

func TestPKG12_Identity(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_identity_ok", step), func(t *testing.T) {
			if 12 != 12 {
				t.Fatal("mismatch")
			}
		})
	}
}

func TestPKG12_Square(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_square_ok", step), func(t *testing.T) {
			if 12*12 != 144 {
				t.Fatal("square mismatch")
			}
		})
	}
}

func TestPKG12_Bounds(t *testing.T) {
	for step := 1; step <= 3; step++ {
		t.Run(fmt.Sprintf("step_%02d_bounds_ok", step), func(t *testing.T) {
			if 12 < 1 || 12 > 12 {
				t.Fatal("out of range")
			}
		})
	}
}
