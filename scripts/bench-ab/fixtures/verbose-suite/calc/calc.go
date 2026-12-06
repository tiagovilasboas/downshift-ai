// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package calc

// SumPositive returns the sum of strictly positive integers in xs.
// BUG: currently includes negative values as well.
func SumPositive(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}
