// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"regexp"
	"strings"
)

var (
	reEslintInvRow  = regexp.MustCompile(`^\s+(\d+:\d+)\s+(error|warning)\s+(.*\S)\s{2,}(\S+)\s*$`)
	reEslintInvPath = regexp.MustCompile(`^[^\s\d✖]`)
	reEslintInvOut  = regexp.MustCompile(`^([\d:,]+) (.*)$`)
)

// eslintInvariant: every problem of the stylish report survives under its
// file, at its line:col, with its severity, rule and message; every other
// non-blank line (paths, summary, fixable line) survives as printed.
func eslintInvariant(in, out []byte) []string {
	rows := map[string]bool{} // path + "\x00" + position + "\x00" + severity rule message
	lines := map[string]bool{}
	path := ""
	for _, l := range splitLines(out) {
		lines[l] = true
		if m := reEslintInvOut.FindStringSubmatch(l); m != nil {
			for _, pos := range strings.Split(m[1], ",") {
				rows[path+"\x00"+pos+"\x00"+m[2]] = true
			}
		} else if reEslintInvPath.MatchString(l) {
			path = l
		}
	}
	var lost []string
	path = ""
	for _, l := range splitLines(in) {
		switch m := reEslintInvRow.FindStringSubmatch(l); {
		case strings.TrimSpace(l) == "":
		case m != nil:
			if !rows[path+"\x00"+m[1]+"\x00"+m[2]+" "+m[4]+" "+m[3]] {
				lost = append(lost, l)
			}
		default:
			if reEslintInvPath.MatchString(l) {
				path = strings.TrimRight(l, " ")
			}
			if !lines[strings.TrimRight(l, " ")] {
				lost = append(lost, l)
			}
		}
	}
	return lost
}
