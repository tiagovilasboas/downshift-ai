// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatDuSizes is du's output: one "SIZE<tab>PATH" row per directory (or
// file, with -a), the size human (-h: 16K, 2.4M, 1,5G) or in blocks (-k). It
// is command-directed: the wrapper names it from the command line.
const FormatDuSizes Format = "du_sizes"

// duKeepRows is how many of the largest rows a cut listing keeps, besides its
// last line. A listing of duKeepRows+duSlack rows or fewer (besides its last
// line) stays raw: a short cut is not worth the reorder.
const (
	duKeepRows = 25
	duSlack    = 5
)

// reDuRow is one du row: a size (right-aligned by macOS du), a tab, the path
// as printed; the alignment spaces are dropped. The size is a
// number with an optional decimal point or comma and an optional unit.
var reDuRow = lazyre.New(`^ *(\d+(?:[.,]\d+)?)([BKMGTPE]?)\t(.+)$`)

// duRow is a row as printed and its size in bytes (or blocks, for -k).
type duRow struct {
	line string
	size float64
}

// compressDuSizes keeps the duKeepRows largest rows, largest first, then the
// last line (the total of the operand, or the -c grand total), then a count of
// the rows left out. A directory is never smaller than anything inside it, so
// the total of every operand ranks among the largest rows. Every kept row is
// as printed; the cut is lossy, and the raw listing (paths only) may be stored
// for recall like any other listing. A row that does not parse keeps the
// output raw.
func compressDuSizes(input []byte) ([]byte, bool, string) {
	lines := commandLines(input)
	if len(lines)-1 <= duKeepRows+duSlack {
		return input, false, "no_compression_gain"
	}
	rows := make([]duRow, len(lines))
	for i, line := range lines {
		m := reDuRow.FindStringSubmatch(line)
		if m == nil {
			return input, false, "du_unrecognized_preserved"
		}
		rows[i] = duRow{line: strings.TrimLeft(line, " "), size: duSize(m[1], m[2])}
	}
	last := rows[len(rows)-1]
	pool := rows[:len(rows)-1]
	sort.SliceStable(pool, func(a, b int) bool { return pool[a].size > pool[b].size })
	var out strings.Builder
	for _, r := range pool[:duKeepRows] {
		out.WriteString(r.line + "\n")
	}
	out.WriteString(last.line + "\n")
	fmt.Fprintf(&out, "… %d more entries (largest %d shown, sorted by size)\n", len(pool)-duKeepRows, duKeepRows)
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "du_rows_omitted"
}

// duSize reads a du size: the number, decimal comma or point, times its unit
// (B, or K, M, G, T, P, E as powers of 1024; none for bytes or -k blocks).
func duSize(num, unit string) float64 {
	n, err := strconv.ParseFloat(strings.Replace(num, ",", ".", 1), 64)
	if err != nil {
		return 0
	}
	for i := strings.Index("BKMGTPE", unit); i > 0; i-- {
		n *= 1024
	}
	return n
}
