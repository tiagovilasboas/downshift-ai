// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// diffStrayDanger reports whether a danger word sits on a stray line, or on a
// preamble line of a bare diff (a git show preamble is its commit block).
//
// The indented message of a commit in a patch log ("git log -p", or a show of
// several commits) is exempt like the first one: a commit says "fix failing
// test" or "handle errors" in prose, the compressors keep those lines
// verbatim, and a nonzero exit never reaches this gate. A danger word on the
// commit line itself, a header, or any other stray line still counts.
func diffStrayDanger(input []byte) bool {
	show := isGitShow(input)
	found, inMessage := false, false
	diffLines(input, func(line, role string) {
		switch {
		case reGitShowCommit.MatchString(line):
			inMessage = true
		case role == "grammar" && line != "":
			// A blank line is grammar after a hunk is used up (diffLines), and
			// it also separates a commit's headers from its message.
			inMessage = false
		case inMessage && (strings.HasPrefix(line, "    ") || line == ""):
			return
		}
		if role == "stray" || (role == "preamble" && !show) {
			found = found || reDangerWord.MatchString(line)
		}
	})
	return found
}
