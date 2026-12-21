// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Lines past the head of a cut table that are not rows (an ERROR or WARN the
// script printed between them) or that reKeepLine must keep are shown after
// the head, within these bounds.
const (
	tableKeepLines      = 50
	tableKeepBytes      = 4 << 10
	tableProseKeepLines = tableKeepLines / 2
	tableProseKeepBytes = tableKeepBytes / 2
	tableKeepLineCut    = 512 // a longer kept line is clipped to this many bytes
	tableHiddenFormat   = "… %d more lines of this table (downshift retrieve)\n"
)

// CutDelimitedTable is the only cut a delimited table gets: nothing up to
// tableWholeBytes (false), and past it the first rows with a count of the rest,
// never a gap between two shown rows. The lines past the head that are not
// rows, or that reKeepLine matches, follow in their order, bounded by
// tableKeepLines and tableKeepBytes. The caller must have the raw text stored.
func CutDelimitedTable(text []byte) ([]byte, bool) {
	if len(text) <= tableWholeBytes {
		return text, false
	}
	end := bytes.LastIndexByte(text[:tableHeadBytes], '\n') + 1
	if end == 0 {
		return text, false // one row over the budget: no whole row to show
	}
	rest := bytes.TrimSuffix(text[end:], []byte("\n"))
	total := bytes.Count(rest, []byte("\n")) + 1
	kept, dropped := tableExtraLines(rest, text)
	var b strings.Builder
	b.Write(text[:end])
	fmt.Fprintf(&b, tableHiddenFormat, total-len(kept))
	for _, l := range kept {
		b.Write(l)
		b.WriteByte('\n')
	}
	if dropped > 0 {
		fmt.Fprintf(&b, "… %d more non-row lines past the %d shown (downshift retrieve)\n", dropped, len(kept))
	}
	return []byte(b.String()), true
}

// tableExtraLines returns the lines of rest to show after the head and how
// many such lines the bounds left out.
func tableExtraLines(rest, text []byte) ([][]byte, int) {
	delim, mode := tableShape(text)
	var kept [][]byte
	used, dropped := 0, 0
	signalCapped, proseCapped := false, false
	for line := range bytes.Lines(rest) {
		line = bytes.TrimRight(line, "\r\n")
		trim := bytes.TrimSpace(line)
		if len(trim) == 0 {
			continue
		}
		isSignal := reKeepLine.Match(trim)
		isRow := mode > 0 && bytes.Count(tableCells(trim, delim), []byte{delim}) >= mode
		if isRow && !isSignal {
			continue
		}
		if signalCapped || (!isSignal && proseCapped) {
			dropped++
			continue
		}
		line = clipLine(line, tableKeepLineCut)
		if !isSignal && (len(kept) >= tableProseKeepLines || used+len(line) > tableProseKeepBytes) {
			proseCapped = true
			dropped++
			continue
		}
		if len(kept) >= tableKeepLines || used+len(line) > tableKeepBytes {
			signalCapped = true
			dropped++
			continue
		}
		kept = append(kept, line)
		used += len(line)
	}
	return kept, dropped
}

// clipLine cuts line to at most n bytes on a rune boundary, marking the cut.
func clipLine(line []byte, n int) []byte {
	if len(line) <= n {
		return line
	}
	for n > 0 && !utf8.RuneStart(line[n]) {
		n--
	}
	return append(line[:n:n], "…"...)
}
