// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

const (
	lsLongMinBytes = 512 // smallest output the pass reads
	lsLongMinRows  = 8   // fewest `ls -l` rows that make a listing worth rewriting
)

// CondenseLsLong rewrites the `ls -l` rows of any shell output (BSD and GNU
// layouts, ACL marks, ISO dates) to `size name`, led by the type letter when
// the entry is not a regular file (`d 4096 src`, `l 9 cur -> v1.2`). It drops
// the permission bits, link count, owner, group and date of each row, the
// `total N` line above a row and the `.` and `..` rows. A row with a danger
// word and every line that is not a row stay verbatim.
//
// It is lossy: the caller stores the original first, and calls it only for a
// command that did not ask about a dropped column. It reports false under 512
// bytes, under 8 rows or under a 10% gain.
func CondenseLsLong(data []byte) ([]byte, bool) {
	if len(data) < lsLongMinBytes || len(data) > MaxProcessableBytes {
		return data, false
	}
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	rows := 0
	for i, l := range lines {
		if reLsTotal.MatchString(l) && i+1 < len(lines) && reLsRow.MatchString(lines[i+1]) {
			continue
		}
		m := reLsRow.FindStringSubmatch(l)
		if m == nil || reKeepLine.MatchString(l) {
			out = append(out, l)
			continue
		}
		rows++
		if m[4] == "." || m[4] == ".." {
			continue
		}
		row := m[2] + " " + m[4]
		if m[1] != "-" {
			row = m[1] + " " + row
		}
		out = append(out, row)
	}
	res := strings.Join(out, "\n")
	if rows < lsLongMinRows || float64(len(data)-len(res)) < rtkMinGain*float64(len(data)) {
		return data, false
	}
	return []byte(res), true
}
