// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatBrewOutdated is the list `brew outdated --verbose` prints (and plain
// `brew outdated` on a terminal): one "name (installed) < latest" row per
// formula, "!=" for a cask. It is command-directed: the wrapper names it from
// the command line.
const FormatBrewOutdated Format = "brew_outdated"

// BrewOutdatedReason names a brew outdated list whose rows lost only their
// parentheses and spaces: every name and version is kept, so the wrapper
// prints it with no marker.
const BrewOutdatedReason = "brew outdated rows joined"

// reBrewRow is one versioned row: a name, one installed version in
// parentheses, the operator and the latest version, all with no space.
var reBrewRow = lazyre.New(`^(\S+) \(([^()\s<!=]+)\) (<|!=) ([^()\s]+)$`)

// compressBrewOutdated writes each versioned row as "name installed<latest"
// (or "!=" for a cask). Any other line (a name-only row, a pinned note,
// several installed versions) is kept as printed, so nothing is lost. A list
// with no versioned row has nothing to join and stays raw.
func compressBrewOutdated(input []byte) ([]byte, bool, string) {
	var out strings.Builder
	joined := 0
	for _, line := range commandLines(input) {
		m := reBrewRow.FindStringSubmatch(line)
		if m == nil {
			out.WriteString(line + "\n")
			continue
		}
		joined++
		out.WriteString(m[1] + " " + m[2] + m[3] + m[4] + "\n")
	}
	if joined == 0 || out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, BrewOutdatedReason
}
