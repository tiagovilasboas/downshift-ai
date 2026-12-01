// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatGtLog is the Graphite CLI's `gt log` stack graph.
const FormatGtLog Format = "gt_log"

// Graphite (`gt`) passes a command it does not own to git and prints two
// lines first:
//
//	Passing command through to git...
//	Running: "git status"
//
// The rest is git's own output, so the git compressors read it once the two
// lines and the blank after them are gone.
var reGtPassthrough = lazyre.New(`\A(?:\x1b\[[0-9;]*m)?Passing command through to git\.\.\.(?:\x1b\[[0-9;]*m)?\nRunning: "git [^"\n]*"\n\n`)

// stripGtPassthrough removes Graphite's pass-through preamble, if any.
func stripGtPassthrough(text []byte) []byte {
	if loc := reGtPassthrough.Get().FindIndex(text); loc != nil {
		return text[loc[1]:]
	}
	return text
}

// `gt log` draws each tracked branch as a block on the stack graph:
//
//	◯ auth-ui (needs restack)
//	│ 57 seconds ago
//	│
//	│ b5cb8f7 - feat: auth-ui
//	│
//
// The compactor drops the lines that hold only graph rails and moves the age
// onto the branch line ("◯ auth-ui (needs restack) · 57 seconds ago"). Every
// branch, commit, junction (├──┘) and any other line stays as printed.
var (
	reGtNode = lazyre.New(`^[│ ]*[◉◯] \S`)
	reGtAge  = lazyre.New(`^([│ ]*)│ (\d+ \w+ ago|just now)$`)
	// reGtDetect needs a branch on the first line and an age line under it.
	reGtDetect = lazyre.New(`\A[◉◯] \S[^\n]*\n│ (?:\d+ \w+ ago|just now)\n`)
)

func isGtLog(input []byte) bool {
	return reGtDetect.Match(input)
}

// gtRailsOnly reports a line of graph rails and spaces with no junction.
func gtRailsOnly(line string) bool {
	return strings.Trim(line, "│ ") == ""
}

// compressGtLog folds the blank rails and the age lines of a `gt log` graph.
func compressGtLog(input []byte) ([]byte, bool, string) {
	lines := strings.Split(strings.TrimSuffix(string(input), "\n"), "\n")
	out := make([]string, 0, len(lines))
	lastNode := -1
	for _, line := range lines {
		switch {
		case reGtNode.MatchString(line):
			out = append(out, line)
			lastNode = len(out) - 1
			continue
		case gtRailsOnly(line):
		case lastNode == len(out)-1 && lastNode >= 0 && reGtAge.MatchString(line):
			out[lastNode] += " · " + reGtAge.FindStringSubmatch(line)[2]
		default:
			out = append(out, line)
		}
		lastNode = -1
	}
	res := strings.Join(out, "\n") + "\n"
	if len(res) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(res), true, "gt_log_rails_folded"
}
