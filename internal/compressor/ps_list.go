// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatPsList is a ps process table (ps aux, ps -ef, ps -eo FIELDS, ps -p,
// ps -u): one header row of column names, one row per process. It is
// command-directed: the wrapper names it from the command line.
const FormatPsList Format = "ps_list"

// PsPaddingReason names a ps table whose padding alone was collapsed: every
// row and every command is kept, so the wrapper prints it with no marker.
const PsPaddingReason = "ps padding stripped"

// psRankRows is how many rows each ranking column keeps: the top 15 by %CPU
// and the top 15 by %MEM (or, for ps -ef, by C and by cumulative TIME), so a
// cut table holds at most 30 processes. psCommandWidth caps a command in a cut
// table; a table that fits keeps its commands whole.
const (
	psRankRows     = 15
	psCommandWidth = 120
)

// psCommandColumns are the header names ps gives a last column that runs to
// the end of the line and may hold spaces.
var psCommandColumns = map[string]bool{"COMMAND": true, "CMD": true, "ARGS": true, "COMM": true, "UCOMM": true}

// Process arguments can carry a credential. RedactSecrets covers tokens,
// bearer values and URL credentials; these cover the option and environment
// forms: --password=x, DB_TOKEN=x, and --api-key x (the value is the next
// word when it does not start with a dash).
var (
	rePsSecretAssign = lazyre.New(`(?i)(\b[\w.-]*(?:password|passwd|token|secret|api[-_]?key)[\w.-]*=)\S+`)
	rePsSecretFlag   = lazyre.New(`(?i)((?:^|\s)--?[\w.-]*(?:password|passwd|token|secret|api[-_]?key)[\w.-]*\s+)[^\s-]\S*`)
)

// psTable is a parsed ps output: the header names and, per row, the column
// values; the last value is the command text as printed when the table has a
// command column.
type psTable struct {
	header  []string
	rows    [][]string
	command bool
}

// compressPsList collapses the column padding of a ps table. A table of more
// than 2*psRankRows processes keeps only the rows an agent reading ps usually
// wants, the heaviest by CPU and by memory, in ps's own order, with long
// commands capped and a count of the rest. ps output is never stored (process
// arguments may carry secrets), so the cut has no recall and the count line
// says so. A line that does not fit the header keeps the whole output raw.
func compressPsList(input []byte) ([]byte, bool, string) {
	t, ok := parsePsTable(commandLines(input))
	if !ok {
		return input, false, "ps_unrecognized_preserved"
	}
	keep, reason := psKeptRows(t)
	var out strings.Builder
	out.WriteString(strings.Join(t.header, " ") + "\n")
	for i, row := range t.rows {
		if keep != nil && !keep[i] {
			continue
		}
		cols := row
		if keep != nil && t.command {
			cols = append(append([]string{}, row[:len(row)-1]...), capRunes(row[len(row)-1], psCommandWidth))
		}
		out.WriteString(psRedact(strings.Join(cols, " ")) + "\n")
	}
	if keep != nil {
		names := psRankNames(t)
		fmt.Fprintf(&out, "… %d more processes (top %d by %s and by %s kept; ps output is not stored, process arguments may carry secrets)\n",
			len(t.rows)-len(keep), psRankRows, names[0], names[1])
	}
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, reason
}

// parsePsTable reads the header and splits every row on runs of spaces: each
// column but a last command column is one word, and the command is the rest
// of the line as printed.
func parsePsTable(lines []string) (psTable, bool) {
	if len(lines) < 2 {
		return psTable{}, false
	}
	t := psTable{header: strings.Fields(lines[0])}
	n := len(t.header)
	if n < 2 {
		return psTable{}, false
	}
	t.command = psCommandColumns[t.header[n-1]]
	for _, line := range lines[1:] {
		row, ok := psRow(line, n, t.command)
		if !ok {
			return psTable{}, false
		}
		t.rows = append(t.rows, row)
	}
	return t, true
}

// psRow splits one row into n columns. With a command column the first n-1
// words are the fields and the rest of the line, inner spacing kept, is the
// command; without one the row must have exactly n words.
func psRow(line string, n int, command bool) ([]string, bool) {
	if strings.ContainsRune(line, '\t') {
		return nil, false
	}
	if !command {
		f := strings.Fields(line)
		return f, len(f) == n
	}
	var row []string
	rest := line
	for len(row) < n-1 {
		rest = strings.TrimLeft(rest, " ")
		end := strings.IndexByte(rest, ' ')
		if end <= 0 {
			return nil, false
		}
		row = append(row, rest[:end])
		rest = rest[end:]
	}
	cmd := strings.TrimRight(strings.TrimLeft(rest, " "), " ")
	if cmd == "" {
		return nil, false
	}
	return append(row, cmd), true
}

// psRankNames are the two columns rows are ranked by: %CPU and %MEM when the
// table has them, else C (recent CPU) and TIME (CPU used so far), as ps -ef
// prints.
func psRankNames(t psTable) [2]string {
	if psColumn(t, "%CPU") >= 0 || psColumn(t, "%MEM") >= 0 {
		return [2]string{"%CPU", "%MEM"}
	}
	return [2]string{"C", "TIME"}
}

// psKeptRows returns nil when the table fits (nothing is cut), else the rows
// to keep: the top psRankRows by each ranking column, or the first
// 2*psRankRows rows when the table has neither column.
func psKeptRows(t psTable) (map[int]bool, string) {
	if len(t.rows) <= 2*psRankRows {
		return nil, PsPaddingReason
	}
	keep := map[int]bool{}
	for _, name := range psRankNames(t) {
		if col := psColumn(t, name); col >= 0 {
			for _, i := range psTop(t.rows, col) {
				keep[i] = true
			}
		}
	}
	if len(keep) == 0 {
		for i := 0; i < 2*psRankRows; i++ {
			keep[i] = true
		}
	}
	return keep, "ps_rows_omitted"
}

// psTop returns the indexes of the psRankRows rows with the largest value in
// column col; equal values keep ps's order.
func psTop(rows [][]string, col int) []int {
	idx := make([]int, len(rows))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return psValue(rows[idx[a]][col]) > psValue(rows[idx[b]][col]) })
	return idx[:psRankRows]
}

// psColumn is the index of a header name, never the command column.
func psColumn(t psTable, name string) int {
	for i, h := range t.header {
		if h == name && !(t.command && i == len(t.header)-1) {
			return i
		}
	}
	return -1
}

// psValue reads a percentage ("12.5", or "12,5" under a decimal-comma
// locale), a count, or a TIME ("30:08.37", "01:02:03", "2-01:02:03") as
// seconds. Anything else ranks last.
func psValue(s string) float64 {
	s = strings.ReplaceAll(s, ",", ".")
	days := 0.0
	if d, rest, ok := strings.Cut(s, "-"); ok {
		n, err := strconv.ParseFloat(d, 64)
		if err != nil {
			return -1
		}
		days, s = n, rest
	}
	total := 0.0
	for _, part := range strings.Split(s, ":") {
		n, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return -1
		}
		total = total*60 + n
	}
	return days*86400 + total
}

// capRunes cuts s to width characters, the last one an ellipsis.
func capRunes(s string, width int) string {
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	return string([]rune(s)[:width-1]) + "…"
}

// psRedact replaces credentials in a process row by [redacted].
func psRedact(row string) string {
	out, _ := RedactSecrets(row)
	out = rePsSecretAssign.ReplaceAllString(out, "${1}"+redactedMark)
	return rePsSecretFlag.ReplaceAllString(out, "${1}"+redactedMark)
}
