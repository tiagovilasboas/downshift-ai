// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"unicode/utf8"
)

// sharedDir returns the directory, up to its last separator, that every line
// starts with, or "" when it is too short to be worth a line of its own. One
// line that is no row of a file in it, such as the output of another command of
// the same call, rules it out: under the header it would read as a path in it.
func sharedDir(files []string, groups map[string]*searchGroup) string {
	dir := files[0]
	for _, f := range files {
		n := 0
		for n < min(len(dir), len(f)-1) && dir[n] == f[n] { // a name always keeps a part of its own
			n++
		}
		dir = dir[:strings.LastIndexAny(dir[:n], `/\`)+1]
		if len(dir) <= searchCapText {
			return ""
		}
	}
	for _, f := range files {
		for _, l := range groups[f].lines {
			if !isSeparator(l) && !strings.HasPrefix(l, dir) {
				return ""
			}
		}
	}
	return dir
}

// capRow cuts a row of file longer than searchCapCells, or than its path and
// searchCapText, never inside a character. A row only a few bytes over is kept:
// the mark would not make it shorter.
func capRow(l, file string) string {
	n := searchCapCells
	if len(file) <= searchPathMax && strings.HasPrefix(l, file) {
		n = max(n, len(file)+searchCapText)
	}
	if len(l) <= n+len(searchCutMark) {
		return l
	}
	for n > 0 && !utf8.RuneStart(l[n]) {
		n--
	}
	return l[:n] + searchCutMark
}
