// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatPrettierCheck is what `prettier --check` prints: "Checking
// formatting...", one "[warn] path" row per file that is not formatted, and a
// closing "[warn] Code style issues found in N files" sentence. It exits 1
// when a file is listed. It is command-directed: the wrapper names it from the
// command line.
const FormatPrettierCheck Format = "prettier_check"

// PrettierCheckReason names a prettier --check report that lost only its
// progress line, the "[warn] " prefixes and the closing advice: every path and
// every other line is kept, so the wrapper prints it with no marker.
const PrettierCheckReason = "prettier check paths kept"

var (
	// rePrettierWarn is one file prettier would reformat.
	rePrettierWarn = lazyre.New(`^\[warn\] (\S.*)$`)
	// rePrettierClosing is the closing sentence of prettier 2 and 3.
	rePrettierClosing = lazyre.New(`^\[warn\] Code style issues (?:found in (?:\d+ files|the above file)|found in the above file\(s\))\. (?:Run Prettier with --write to fix|Forgot to run Prettier\?)\.?$`)
)

// compressPrettierCheck prints each unformatted path bare and one closing
// count line. "Checking formatting..." goes; any other line (an [error] with
// its code frame, a notice) is kept as printed. A report with no listed path
// stays raw.
func compressPrettierCheck(input []byte) ([]byte, bool, string) {
	var out strings.Builder
	paths, closed := 0, false
	for _, line := range commandLines(input) {
		switch {
		case line == "Checking formatting...":
		case rePrettierClosing.MatchString(line):
			closed = true
		case rePrettierWarn.MatchString(line):
			paths++
			out.WriteString(rePrettierWarn.FindStringSubmatch(line)[1] + "\n")
		default:
			out.WriteString(line + "\n")
		}
	}
	if paths == 0 || !closed {
		return input, false, "no_compression_gain"
	}
	noun := "files"
	if paths == 1 {
		noun = "file"
	}
	fmt.Fprintf(&out, "prettier: %d %s not formatted (--write fixes)\n", paths, noun)
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, PrettierCheckReason
}
