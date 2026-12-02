// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

var (
	// rePipName is a distribution name; rePipVersion starts with a digit.
	rePipName    = lazyre.New(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	rePipVersion = lazyre.New(`^[0-9][0-9A-Za-z.+!_-]*$`)
)

// FormatPipList is the table `pip list` and `uv pip list` print: a "Package
// Version" header, a row of dashes, then one padded row per package
// (`--outdated` adds Latest and Type columns). It is command-directed: the
// wrapper names it from the command line.
const FormatPipList Format = "pip_list"

// PipListReason names a pip list table that lost only its column padding and,
// for the two-column list, its header and dashes: every name and version is
// kept, so the wrapper prints it with no marker.
const PipListReason = "pip list padding dropped"

// pipListColumns are the headers this rewrite knows. A table with another
// header (the editable project location column, whose paths may hold spaces)
// stays raw.
var pipListColumns = [][]string{{"Package", "Version"}, {"Package", "Version", "Latest", "Type"}}

// compressPipList rewrites each row as its fields joined by one space. The
// two-column list drops its header and dashes, since a "name version" row
// reads the same without them; the outdated list keeps its header. Any row
// with another number of fields keeps the whole table raw.
func compressPipList(input []byte) ([]byte, bool, string) {
	lines := commandLines(input)
	if len(lines) < 3 {
		return input, false, "no_compression_gain"
	}
	header := strings.Fields(lines[0])
	if !knownPipHeader(header) || !pipDashes(lines[1], len(header)) {
		return input, false, "pip_list_unknown_header"
	}
	var out strings.Builder
	if len(header) > 2 {
		out.WriteString(strings.Join(header, " ") + "\n")
	}
	for _, line := range lines[2:] {
		fields := strings.Fields(line)
		if len(fields) != len(header) || !pipRow(fields) {
			return input, false, "pip_list_unknown_row"
		}
		out.WriteString(strings.Join(fields, " ") + "\n")
	}
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, PipListReason
}

func knownPipHeader(header []string) bool {
	for _, cols := range pipListColumns {
		if strings.Join(cols, " ") == strings.Join(header, " ") {
			return true
		}
	}
	return false
}

// pipDashes reports whether line is n groups of dashes.
func pipDashes(line string, n int) bool {
	groups := strings.Fields(line)
	if len(groups) != n {
		return false
	}
	for _, g := range groups {
		if strings.Trim(g, "-") != "" {
			return false
		}
	}
	return true
}

// pipRow reports whether fields read as a package row: a name, then versions,
// then (outdated list) the wheel or sdist type.
func pipRow(fields []string) bool {
	if !rePipName.MatchString(fields[0]) || !rePipVersion.MatchString(fields[1]) {
		return false
	}
	if len(fields) == 4 {
		return rePipVersion.MatchString(fields[2]) && (fields[3] == "wheel" || fields[3] == "sdist")
	}
	return true
}
