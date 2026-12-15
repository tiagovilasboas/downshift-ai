// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"sort"
	"strings"
)

// addedLines counts the lines of next that are not in prev, as a line diff
// would, ignoring order. A trailing newline does not make a line.
func addedLines(prev, next string) int {
	next = strings.TrimSuffix(next, "\n")
	if next == "" {
		return 0
	}
	have := map[string]int{}
	if prev = strings.TrimSuffix(prev, "\n"); prev != "" {
		for _, l := range strings.Split(prev, "\n") {
			have[l]++
		}
	}
	n := 0
	for _, l := range strings.Split(next, "\n") {
		if have[l] > 0 {
			have[l]--
			continue
		}
		n++
	}
	return n
}

// finish computes the verified share and the percentiles of lines added per
// edit turn, then drops the per-turn counts.
func (t *Turns) finish() {
	t.VerifiedPct = pct(int64(t.Verified), int64(t.Edit))
	sort.Ints(t.lines)
	t.LinesP50, t.LinesP90 = percentile(t.lines, 50), percentile(t.lines, 90)
	t.lines = nil
}

// percentile is the nearest-rank p-th percentile of sorted; 0 when empty.
func percentile(sorted []int, p int) int {
	if len(sorted) == 0 {
		return 0
	}
	i := (p*len(sorted)+99)/100 - 1
	if i < 0 {
		i = 0
	}
	return sorted[i]
}
