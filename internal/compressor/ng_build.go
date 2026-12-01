// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Angular's application builder, as `ng build` prints it.
var (
	reNgBuildSpinner = lazyre.New(`^[❯✔-] Building\.\.\.$`)
	// "Initial chunk files   | Names | Raw size | Estimated transfer size"; a
	// build without optimisation has no transfer column.
	reNgBuildHeader = lazyre.New(`^(Initial|Lazy) chunk files\s+\| Names\s+\|\s+Raw size(?: \| Estimated transfer size)?$`)
	reNgBuildRow    = lazyre.New(`^\S+\s+\| \S+\s+\|\s+(\d+(?:\.\d+)?) (bytes|kB|MB)(?: \|\s+(\d+(?:\.\d+)?) (bytes|kB|MB))?$`)
	reNgBuildTotal  = lazyre.New(`^\s+\| Initial total\s+\|`)
	reNgBuildDone   = lazyre.New(`^Application bundle generation complete\. \[\d+(?:\.\d+)? seconds\]$`)
	reNgBuildOutput = lazyre.New(`^Output location: `)
	// A warning, an error or a budget message keeps the build raw.
	reNgBuildDiagnostic = lazyre.New(`(?im)^\s*(?:▲ )?\[(?:WARNING|ERROR)\]|^\s*(?:Warning|Error):|budget`)
)

// ngBuildFoldMin is the fewest lazy chunk rows that fold into one count line.
const ngBuildFoldMin = 3

// isNgBuild returns true if input has the application builder's chunk table
// and completion line.
func isNgBuild(input []byte) bool {
	return bytes.Contains(input, []byte("Initial chunk files")) &&
		bytes.Contains(input, []byte("Application bundle generation complete."))
}

// compressNgBuild keeps the initial chunk table, its total, the completion
// line and the output location as printed, drops the spinner lines and folds
// the lazy chunk table, when it has ngBuildFoldMin rows or more, into one
// line with the chunk count and the summed sizes. The full table stays in
// the stored original. Any other line keeps the build raw.
func compressNgBuild(input []byte) ([]byte, bool, string) {
	if reNgBuildDiagnostic.Match(input) {
		return input, false, "ng_build_diagnostic_preserved"
	}
	var kept []string
	var lazy []string
	var lazyRaw, lazyTransfer float64
	hasTransfer := false
	section := ""
	done := false
	for _, line := range bytes.Split(input, []byte("\n")) {
		s := string(line)
		switch {
		case len(bytes.TrimSpace(line)) == 0:
			if section == "Initial" {
				kept = append(kept, "")
			}
			section = ""
		case reNgBuildSpinner.Match(line):
		case reNgBuildHeader.Match(line):
			section = string(reNgBuildHeader.FindSubmatch(line)[1])
			if section == "Initial" {
				kept = append(kept, s)
			} else {
				hasTransfer = bytes.Contains(line, []byte("transfer"))
			}
		case reNgBuildRow.Match(line) && section != "":
			if section == "Initial" {
				kept = append(kept, s)
				continue
			}
			m := reNgBuildRow.FindSubmatch(line)
			lazy = append(lazy, s)
			lazyRaw += ngBuildBytes(m[1], m[2])
			if len(m[3]) > 0 {
				lazyTransfer += ngBuildBytes(m[3], m[4])
			}
		case reNgBuildTotal.Match(line):
			kept = append(kept, s, "")
		case reNgBuildDone.Match(line):
			done = true
			kept = append(kept, ngBuildLazyLines(lazy, lazyRaw, lazyTransfer, hasTransfer)...)
			kept = append(kept, s)
		case reNgBuildOutput.Match(line):
			kept = append(kept, s)
		default:
			return input, false, "ng_build_unrecognised_line_preserved"
		}
	}
	if !done {
		return input, false, "ng_build_incomplete_preserved"
	}
	out := []byte(joinLines(kept))
	if len(out) >= len(input) {
		return input, false, "ng_build_no_saving"
	}
	return out, true, "ng_build_compacted"
}

// ngBuildLazyLines is the lazy chunk part of the compact output: the rows as
// printed below ngBuildFoldMin, else one count line.
func ngBuildLazyLines(rows []string, raw, transfer float64, hasTransfer bool) []string {
	if len(rows) == 0 {
		return nil
	}
	if len(rows) < ngBuildFoldMin {
		return append(append([]string{}, rows...), "")
	}
	line := fmt.Sprintf("Lazy chunk files: %d chunks, %s raw", len(rows), ngBuildSize(raw))
	if hasTransfer {
		line += fmt.Sprintf(", %s estimated transfer", ngBuildSize(transfer))
	}
	return []string{line, ""}
}

// ngBuildBytes converts one printed size to bytes (Angular uses 1000-based kB).
func ngBuildBytes(num, unit []byte) float64 {
	v, _ := strconv.ParseFloat(string(num), 64)
	switch string(unit) {
	case "kB":
		return v * 1000
	case "MB":
		return v * 1000 * 1000
	}
	return v
}

// ngBuildSize prints a byte count the way Angular's table does.
func ngBuildSize(b float64) string {
	switch {
	case b >= 1000*1000:
		return fmt.Sprintf("%.2f MB", b/1000/1000)
	case b >= 1000:
		return fmt.Sprintf("%.2f kB", b/1000)
	}
	return fmt.Sprintf("%.0f bytes", b)
}

// joinLines joins lines with newlines and ends with one.
func joinLines(lines []string) string {
	var buf bytes.Buffer
	for _, l := range lines {
		buf.WriteString(l)
		buf.WriteByte('\n')
	}
	return buf.String()
}
