// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"sort"
)

// diffContext is the unchanged lines a unified diff prints around a change.
const diffContext = 3

// diffHunk replaces a[a0:a1] with b[b0:b1].
type diffHunk struct{ a0, a1, b0, b1 int }

// unifiedDiffSize estimates the bytes of a unified diff (hunk headers, context,
// removed and added lines) from old to cur in O(n log n): lines that occur once
// on each side anchor the match, so a region with no such line counts as fully
// replaced and the size errs high, never low on savings.
func unifiedDiffSize(old, cur string) int64 {
	a, b := diffLines(old), diffLines(cur)
	var hunks []diffHunk
	prevA, prevB := 0, 0
	for _, anchor := range append(uniqueAnchors(a, b), [2]int{len(a), len(b)}) {
		h := diffHunk{prevA, anchor[0], prevB, anchor[1]}
		prevA, prevB = anchor[0]+1, anchor[1]+1
		for h.a0 < h.a1 && h.b0 < h.b1 && a[h.a0] == b[h.b0] {
			h.a0, h.b0 = h.a0+1, h.b0+1
		}
		for h.a0 < h.a1 && h.b0 < h.b1 && a[h.a1-1] == b[h.b1-1] {
			h.a1, h.b1 = h.a1-1, h.b1-1
		}
		if h.a0 < h.a1 || h.b0 < h.b1 {
			hunks = append(hunks, h)
		}
	}
	var size int
	for i := 0; i < len(hunks); {
		j := i
		for j+1 < len(hunks) && hunks[j+1].a0-hunks[j].a1 <= 2*diffContext {
			j++
		}
		first, last := hunks[i], hunks[j]
		start, end := max(first.a0-diffContext, 0), min(last.a1+diffContext, len(a))
		bStart := first.b0 - (first.a0 - start)
		size += len(fmt.Sprintf("@@ -%d,%d +%d,%d @@\n", start+1, end-start, bStart+1, last.b1+(end-last.a1)-bStart))
		for _, line := range a[start:end] {
			size += len(line) + 1 // context or "-" line
		}
		for _, h := range hunks[i : j+1] {
			for _, line := range b[h.b0:h.b1] {
				size += len(line) + 1 // "+" line
			}
		}
		i = j + 1
	}
	return int64(size)
}

// diffLines splits s keeping each line's ending.
func diffLines(s string) []string {
	spans := splitLineSpans(s)
	out := make([]string, len(spans))
	for i, sp := range spans {
		out[i] = s[sp.start:sp.end]
	}
	return out
}

// uniqueAnchors returns the longest run, in order on both sides, of (a, b)
// index pairs of lines that occur exactly once in each.
func uniqueAnchors(a, b []string) [][2]int {
	type seen struct{ na, nb, ib int }
	lines := make(map[string]seen, len(a))
	for _, l := range a {
		s := lines[l]
		s.na++
		lines[l] = s
	}
	for i, l := range b {
		if s, ok := lines[l]; ok {
			s.nb, s.ib = s.nb+1, i
			lines[l] = s
		}
	}
	var pairs [][2]int
	var tails, prev []int // patience sorting over the b indexes
	for i, l := range a {
		s := lines[l]
		if s.na != 1 || s.nb != 1 {
			continue
		}
		n := len(pairs)
		pairs = append(pairs, [2]int{i, s.ib})
		k := sort.Search(len(tails), func(k int) bool { return pairs[tails[k]][1] >= s.ib })
		if k == len(tails) {
			tails = append(tails, n)
		} else {
			tails[k] = n
		}
		p := -1
		if k > 0 {
			p = tails[k-1]
		}
		prev = append(prev, p)
	}
	if len(tails) == 0 {
		return nil
	}
	out := make([][2]int, len(tails))
	for k, n := len(tails)-1, tails[len(tails)-1]; k >= 0; k, n = k-1, prev[n] {
		out[k] = pairs[n]
	}
	return out
}
