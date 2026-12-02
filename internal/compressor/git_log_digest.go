// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Stored digest of a default-format `git log` (also --stat). It prints the
// first gitLogDigestCommits commits as one cut line each, a stat block shrunk
// to its totals, and counts the rest. Like the one-line digest it prints only
// once CCR stored the raw output, so the cut subjects, the per-file stat rows
// and the older commits come back with `downshift retrieve`.

// reGitStatTotals picks the counts out of a stat summary line.
var reGitStatTotals = lazyre.New(`^ (\d+) files? changed(?:, (\d+) insertions?\(\+\))?(?:, (\d+) deletions?\(-\))?$`)

// gitLogFullDigest renders a default-format log, or a log with patches
// (gitLogPatchDigest); false when input is neither.
func gitLogFullDigest(input []byte) ([]byte, bool) {
	entries, ok := parseGitLog(string(input))
	if !ok {
		return gitLogPatchDigest(input)
	}
	var b strings.Builder
	for i, e := range entries {
		if i == gitLogDigestCommits {
			fmt.Fprintf(&b, "... +%d more commits\n", len(entries)-i)
			break
		}
		b.WriteString(cutRunes(e.line(), gitLogDigestWidth) + statSuffix(e.stat) + "\n")
	}
	return []byte(b.String()), true
}

// statSuffix is " [3 files +5 -2]" for a commit's stat block, "" for none.
func statSuffix(stat []string) string {
	if len(stat) == 0 {
		return ""
	}
	m := reGitStatTotals.FindStringSubmatch(stat[len(stat)-1])
	if m == nil {
		return ""
	}
	s := " [" + m[1] + " files"
	if m[2] != "" {
		s += " +" + m[2]
	}
	if m[3] != "" {
		s += " -" + m[3]
	}
	return s + "]"
}
