// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"regexp"
	"strings"
)

var (
	reGolangciInvRow = regexp.MustCompile(`^(\S+\.go):(\d+(?::\d+)?):\s+(.*\S)\s+\(([a-z0-9_-]+)\)\s*$`)
	reGolangciInvOut = regexp.MustCompile(`^(\d+(?::\d+)?) ([a-z0-9_-]+) (.*)$`)
)

// golangciLintInvariant: every issue survives under its file, at its
// line:col, with its linter and message; every other non-blank line (source,
// caret, summary) survives with only its leading whitespace changed.
func golangciLintInvariant(in, out []byte) []string {
	rows := map[string]bool{} // path + "\x00" + position + " " + linter + " " + message
	lines := map[string]bool{}
	path := ""
	for _, l := range splitLines(out) {
		lines[strings.TrimSpace(l)] = true
		if m := reGolangciInvOut.FindStringSubmatch(l); m != nil {
			rows[path+"\x00"+l] = true
		} else if strings.HasSuffix(l, ".go") && !strings.HasPrefix(l, " ") {
			path = l
		}
	}
	var lost []string
	for _, l := range splitLines(in) {
		switch m := reGolangciInvRow.FindStringSubmatch(l); {
		case strings.TrimSpace(l) == "":
		case m != nil:
			if !rows[m[1]+"\x00"+m[2]+" "+m[4]+" "+m[3]] {
				lost = append(lost, l)
			}
		case !lines[strings.TrimSpace(l)]:
			lost = append(lost, l)
		}
	}
	return lost
}
