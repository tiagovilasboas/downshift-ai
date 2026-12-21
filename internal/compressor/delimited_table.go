// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "bytes"

// Delimited tables: rows of `a|b|c` or tab-separated cells printed by a script,
// a query or `gh`. Each row is a record the agent asked for, so a cut in the
// middle hides answers instead of noise, and the agent runs the command again.
const (
	tableMinRows     = 8        // fewer rows are not worth recognising
	tableMinDelims   = 2        // three cells or more
	tableRowPct      = 80       // share of the lines that must be rows
	tableWholeBytes  = 16 << 10 // a table up to this size is shown whole
	tableHeadBytes   = 8 << 10  // rows shown of a larger one
	tableMaxLineRead = 4096     // bytes of a line read to count its cells
)

// IsDelimitedTable reports whether text is mostly rows of one table: at least
// tableRowPct of its non-blank lines hold the most common count (two or more) of
// the same delimiter, or more when a free-text cell holds it too. A CI log, whose
// job and step columns are tabs before a timestamp, is a log, not a table.
func IsDelimitedTable(text []byte) bool {
	_, mode := tableShape(text)
	return mode > 0
}

// tableShape returns the delimiter of the table text holds and the fewest
// delimiters a row has (mode); mode 0 means text is not a table.
func tableShape(text []byte) (byte, int) {
	for _, delim := range []byte{'|', '\t'} {
		if mode := delimitedRows(text, delim); mode > 0 {
			return delim, mode
		}
	}
	return 0, 0
}

// tableCells is the part of a trimmed, non-blank line whose delimiters count.
func tableCells(line []byte, delim byte) []byte {
	line = line[:min(len(line), tableMaxLineRead)]
	if delim == '\t' {
		line = trimIndent(line)
	}
	return line
}

func delimitedRows(text []byte, delim byte) int {
	counts := map[int]int{}
	lines, logs := 0, 0
	for line := range bytes.Lines(text) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		lines++
		line = tableCells(line, delim)
		if delim == '\t' && isCILogLine(line) {
			logs++
		}
		if n := bytes.Count(line, []byte{delim}); n >= tableMinDelims {
			counts[n]++
		}
	}
	if lines < tableMinRows || logs*2 > lines {
		return 0
	}
	mode := 0
	for n, c := range counts {
		if c > counts[mode] || (c == counts[mode] && n < mode) {
			mode = n
		}
	}
	rows := 0
	for n, c := range counts {
		if n >= mode {
			rows += c
		}
	}
	if mode == 0 || rows*100 < lines*tableRowPct {
		return 0
	}
	return mode
}

// trimIndent drops the line number of a numbered file read and the code
// indentation after it (`12\t\tcode`), whose tabs separate no cells.
func trimIndent(line []byte) []byte {
	rest := bytes.TrimLeft(line, "0123456789")
	if code := bytes.TrimLeft(rest, "\t"); len(rest)-len(code) >= 2 {
		return code
	}
	return line
}

// isCILogLine matches a `gh run view --log` line: job, step, then a timestamp.
func isCILogLine(line []byte) bool {
	cells := bytes.SplitN(line, []byte{'\t'}, 3)
	if len(cells) < 3 {
		return false
	}
	c := bytes.TrimPrefix(cells[2], []byte("\ufeff"))
	return len(c) > 10 && c[4] == '-' && c[7] == '-' && c[10] == 'T'
}
