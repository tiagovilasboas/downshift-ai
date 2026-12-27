// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// diffHoldsOtherText reports text after the last line a hunk declares that is
// no commit block: another command of the same call printed it (`git diff a;
// cat b`). A per-file summary would drop it unsaid.
func diffHoldsOtherText(input []byte) bool {
	found, commit := false, false
	diffLines(input, func(line, role string) {
		switch {
		case role != "stray" && strings.HasPrefix(line, "diff --"):
			commit = false
		case role == "stray" && reGitShowCommit.MatchString(line):
			commit = true
		case role == "stray" && !commit && strings.TrimSpace(line) != "":
			found = true
		}
	})
	return found
}
