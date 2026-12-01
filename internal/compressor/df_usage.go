// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatDfUsage is df's table: a header from "Filesystem" to "Mounted on",
// then one row per mount. It is command-directed: the wrapper names it from
// the command line.
const FormatDfUsage Format = "df_usage"

// DfPaddingReason names a df table whose column padding alone was collapsed:
// every row and value is kept, so the wrapper prints it with no marker.
const DfPaddingReason = "df padding stripped"

// reDfValue is one df value column: a size or count with an optional unit
// (460Gi, 1.6G, 1,5G, 1024), a percentage, or "-" where df has none.
var reDfValue = lazyre.New(`^(?:\d+(?:[.,]\d+)?[A-Za-z]*|\d+%|-)$`)

// compressDfUsage collapses the runs of spaces between df's columns. The
// filesystem name and the mount point are kept exactly as printed, inner
// spaces included ("map auto_home"); only the padding between columns goes.
// A row that does not hold the header's value columns (a wrapped long
// filesystem name, an unknown layout) keeps the output raw.
func compressDfUsage(input []byte) ([]byte, bool, string) {
	lines := commandLines(input)
	head := strings.Fields(lines[0])
	n := len(head) - 3 // the value columns between Filesystem and "Mounted on"
	if len(lines) < 2 || n < 1 || head[0] != "Filesystem" || strings.Join(head[len(head)-2:], " ") != "Mounted on" {
		return input, false, "df_unrecognized_preserved"
	}
	var out strings.Builder
	out.WriteString(strings.Join(head, " ") + "\n")
	for _, line := range lines[1:] {
		row, ok := dfRow(line, n)
		if !ok {
			return input, false, "df_unrecognized_preserved"
		}
		out.WriteString(row + "\n")
	}
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, DfPaddingReason
}

// dfRow finds the first run of n value words with a word after it: the
// filesystem is the text before the run, the mount point the text after it,
// both as printed.
func dfRow(line string, n int) (string, bool) {
	words, starts := dfWords(line)
	for i := 1; i+n < len(words); i++ {
		if !dfValues(words[i : i+n]) {
			continue
		}
		fs := strings.TrimRight(line[:starts[i]], " ")
		mount := line[starts[i+n]:]
		return fs + " " + strings.Join(words[i:i+n], " ") + " " + mount, true
	}
	return "", false
}

func dfValues(words []string) bool {
	for _, w := range words {
		if !reDfValue.MatchString(w) {
			return false
		}
	}
	return true
}

// dfWords splits a line on spaces and returns each word with its offset.
func dfWords(line string) ([]string, []int) {
	var words []string
	var starts []int
	for i := 0; i < len(line); {
		if line[i] == ' ' {
			i++
			continue
		}
		j := i
		for j < len(line) && line[j] != ' ' {
			j++
		}
		words, starts = append(words, line[i:j]), append(starts, i)
		i = j
	}
	return words, starts
}
