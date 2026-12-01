// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"path"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Stat block compactor (the --stat output of diff, log and show).
//
// A stat block is one padded line per file, " path | N +++---", then a summary
// line. What an agent reads the block for is which files changed and by how
// much, so the histogram bars and the column padding go, the `path | N` counts
// stay, and files are grouped by directory ("dir: a.go 12, b.go 3") so a long
// shared prefix prints once. The summary line stays verbatim. The bars are not
// derivable from the counts, so the form is lossy; the caller keeps the raw
// output in CCR.

// reGitStatFile matches " path | 12 ++--", " path | 0" and " path | Bin 0 -> 12 bytes".
var reGitStatFile = lazyre.New(`^ (\S.*?) +\| +(\d+|Bin(?: \d+ -> \d+ bytes)?|Unmerged)(?: [+-]*)?$`)

// reGitStatSummary matches " 3 files changed, 5 insertions(+), 2 deletions(-)".
var reGitStatSummary = lazyre.New(`^ \d+ files? changed(?:, \d+ insertions?\(\+\))?(?:, \d+ deletions?\(-\))?$`)

// isGitStatBlock reports whether lines are a whole stat block: file lines then
// the summary line.
func isGitStatBlock(lines []string) bool {
	if len(lines) < 2 || !reGitStatSummary.MatchString(lines[len(lines)-1]) {
		return false
	}
	for _, l := range lines[:len(lines)-1] {
		if !reGitStatFile.MatchString(l) {
			return false
		}
	}
	return true
}

// compactStatLines renders a stat block grouped by directory; nil for no block.
func compactStatLines(lines []string) []string {
	if len(lines) == 0 {
		return nil
	}
	var dirs []string
	groups := map[string][]string{}
	for _, l := range lines[:len(lines)-1] {
		m := reGitStatFile.FindStringSubmatch(l)
		dir, base := ".", m[1]
		if i := strings.LastIndex(m[1], "/"); i >= 0 && !strings.Contains(m[1], "=>") {
			dir, base = path.Dir(m[1]), m[1][i+1:]
		}
		if _, seen := groups[dir]; !seen {
			dirs = append(dirs, dir)
		}
		groups[dir] = append(groups[dir], base+" "+m[2]+binTail(l, m[2]))
	}
	out := make([]string, 0, len(dirs)+1)
	for _, d := range dirs {
		out = append(out, d+": "+strings.Join(groups[d], ", "))
	}
	return append(out, strings.TrimPrefix(lines[len(lines)-1], " "))
}

// binTail returns the " 0 -> 12 bytes" tail of a binary-file line, else "".
func binTail(line, count string) string {
	if count != "Bin" {
		return ""
	}
	if i := strings.Index(line, "Bin "); i >= 0 {
		return line[i+3:]
	}
	return ""
}

// isGitStatOnly reports whether input is just a stat block (a bare diff --stat).
func isGitStatOnly(input []byte) bool {
	s := strings.TrimSuffix(string(input), "\n")
	return s != "" && isGitStatBlock(strings.Split(s, "\n"))
}

// compressGitStatOnly compacts a bare diff --stat output.
func compressGitStatOnly(input []byte) ([]byte, bool, string) {
	lines := strings.Split(strings.TrimSuffix(string(input), "\n"), "\n")
	out := strings.Join(compactStatLines(lines), "\n") + "\n"
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, fmt.Sprintf("compressed diff stat (%d files)", len(lines)-1)
}
