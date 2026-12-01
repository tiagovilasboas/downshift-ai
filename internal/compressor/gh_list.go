// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// gh pr list and gh issue list in a pipe (non-TTY) print one tab-separated row
// per item. Nothing in a row tells it from any other tab-separated table, so
// the command names the format (command-directed, like ls and find).
//
//	gh pr list:    <number>\t<title>\t<branch>\t<state>\t<createdAt>
//	gh issue list: <number>\t<state>\t<title>\t<labels>\t<updatedAt>
//
// The columns differ by gh version: a row is read by its column count and
// the shape of its number and state columns, and any other row keeps the
// whole output raw. The timestamp is dropped; a title over ghListTitleMax
// characters is cut, unless it carries a danger word.
const (
	FormatGhPrList    Format = "gh_pr_list"    // gh pr list; command-directed
	FormatGhIssueList Format = "gh_issue_list" // gh issue list; command-directed

	ghListTitleMax = 80
)

var (
	reGhListNumber = lazyre.New(`^[0-9]+$`)
	reGhListState  = lazyre.New(`^[A-Z_]+$`)
)

// compressGhPrList rewrites each row as "#N state title (branch)".
func compressGhPrList(input []byte) ([]byte, bool, string) {
	var b strings.Builder
	rows := 0
	for _, line := range commandLines(input) {
		f := strings.Split(line, "\t")
		if len(f) != 5 || !reGhListNumber.MatchString(f[0]) || !reGhListState.MatchString(f[3]) {
			return input, false, "gh_pr_list_unrecognized_line_preserved"
		}
		if ghListDropsDanger(f[4:5]) {
			return input, false, "gh_pr_list_danger_line_preserved"
		}
		fmt.Fprintf(&b, "#%s %s %s (%s)\n", f[0], strings.ToLower(f[3]), cutTitle(f[1], ghListTitleMax), f[2])
		rows++
	}
	return ghListResult(input, b.String(), fmt.Sprintf("compressed gh pr list (%d pull requests)", rows))
}

// compressGhIssueList rewrites each row as "#N state title [labels]".
func compressGhIssueList(input []byte) ([]byte, bool, string) {
	var b strings.Builder
	rows := 0
	for _, line := range commandLines(input) {
		f := strings.Split(line, "\t")
		if len(f) != 5 || !reGhListNumber.MatchString(f[0]) || !reGhListState.MatchString(f[1]) {
			return input, false, "gh_issue_list_unrecognized_line_preserved"
		}
		if ghListDropsDanger(f[4:5]) {
			return input, false, "gh_issue_list_danger_line_preserved"
		}
		fmt.Fprintf(&b, "#%s %s %s", f[0], strings.ToLower(f[1]), cutTitle(f[2], ghListTitleMax))
		if f[3] != "" {
			fmt.Fprintf(&b, " [%s]", f[3])
		}
		b.WriteByte('\n')
		rows++
	}
	return ghListResult(input, b.String(), fmt.Sprintf("compressed gh issue list (%d issues)", rows))
}

func ghListResult(input []byte, out, reason string) ([]byte, bool, string) {
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, reason
}

// ghListDropsDanger reports whether a column the rewrite drops carries a
// danger word; the output then stays raw.
func ghListDropsDanger(dropped []string) bool {
	for _, s := range dropped {
		if reDangerWord.MatchString(s) {
			return true
		}
	}
	return false
}

// cutTitle cuts s to max characters plus "...". A title with a danger word
// is kept whole, so no failure mention is cut away.
func cutTitle(s string, max int) string {
	if utf8.RuneCountInString(s) <= max || reDangerWord.MatchString(s) {
		return s
	}
	n := 0
	for i := range s {
		if n == max {
			return strings.TrimRight(s[:i], " ") + "..."
		}
		n++
	}
	return s
}
