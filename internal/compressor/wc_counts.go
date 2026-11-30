// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// wc pads each count to a fixed width. The compactor strips the leading
// padding and the runs of spaces between columns; every count and every name
// (the `total` row included) stays as printed. A line that is not a row of
// counts and a name keeps the whole output raw.
var reWcCountsRow = lazyre.New(`^\s*(\d+(?:\s+\d+)*)\s+(\S.*)$`)

var reWcCountsSpaces = lazyre.New(`\s+`)

// compressWcCounts strips the alignment padding of wc output.
func compressWcCounts(input []byte) ([]byte, bool, string) {
	lines := commandLines(input)
	var out strings.Builder
	for _, line := range lines {
		m := reWcCountsRow.FindStringSubmatch(line)
		if m == nil {
			return input, false, "wc_unrecognized_line_preserved"
		}
		out.WriteString(reWcCountsSpaces.ReplaceAllString(m[1], " "))
		out.WriteByte(' ')
		out.WriteString(m[2])
		out.WriteByte('\n')
	}
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "wc padding stripped"
}
