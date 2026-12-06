// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package calc

import "testing"

func TestSumPositive_AllPositive(t *testing.T) {
	if got := SumPositive([]int{1, 2, 3, 4}); got != 10 {
		t.Fatalf("got %d, want 10", got)
	}
}

func TestSumPositive_Mixed(t *testing.T) {
	if got := SumPositive([]int{-5, 3, -2, 7, 0}); got != 10 {
		t.Fatalf("got %d, want 10", got)
	}
}

func TestSumPositive_AllNegative(t *testing.T) {
	if got := SumPositive([]int{-1, -2, -3}); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}
