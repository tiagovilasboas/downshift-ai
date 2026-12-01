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
// counts and a name keeps the whole output raw. When every file row names a path
// in the same directory, that directory prints once on the first line and the
// rows keep the rest of the name; the last `total` row stays as it is.
var reWcCountsRow = lazyre.New(`^\s*(\d+(?:\s+\d+)*)\s+(\S.*)$`)

var reWcCountsSpaces = lazyre.New(`\s+`)

// compressWcCounts strips the alignment padding of wc output.
func compressWcCounts(input []byte) ([]byte, bool, string) {
	lines := commandLines(input)
	counts := make([]string, len(lines))
	names := make([]string, len(lines))
	for i, line := range lines {
		m := reWcCountsRow.FindStringSubmatch(line)
		if m == nil {
			return input, false, "wc_unrecognized_line_preserved"
		}
		counts[i], names[i] = reWcCountsSpaces.ReplaceAllString(m[1], " "), m[2]
	}
	dir := wcSharedDir(names)
	var out strings.Builder
	if dir != "" {
		out.WriteString(dir + "\n")
	}
	for i := range lines {
		name := names[i]
		if dir != "" && !(i == len(names)-1 && name == "total") {
			name = name[len(dir):]
		}
		out.WriteString(counts[i] + " " + name + "\n")
	}
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "wc padding stripped"
}

// wcSharedDir returns the directory every file row shares ("src/app/"), or ""
// when there are fewer than three file rows, one has no directory or they
// differ. The last row is wc's total when it reads `total`.
func wcSharedDir(names []string) string {
	files := names
	if n := len(files); n > 1 && files[n-1] == "total" {
		files = files[:n-1]
	}
	if len(files) < 3 {
		return ""
	}
	dir := parentDir(files[0])
	for _, name := range files[1:] {
		if dir == "" || parentDir(name) != dir {
			return ""
		}
	}
	return dir
}
