// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// decideWcGlob wraps `wc -l FILE_GLOB...`, the one command whose unquoted
// glob the policy accepts: a count of lines over the files a pattern names.
// The shell expands the pattern before downshift runs, so the program sees a
// list of plain files and the policy checks that list as for any wc call.
//
// A glob is safe here only because of where it may sit: the wildcard is in the
// last path segment, and the word starts with a literal letter, digit, "_" or
// ".", so no expansion can begin with "-" (a file named --files0-from=x
// cannot be read as an option) and none can reach /dev, /proc or /sys through
// a wildcard in a directory name. Brackets, braces, tilde and every other
// metacharacter keep the command refused.
func decideWcGlob(trimmed, exe string) Decision {
	// Split on the space byte only: strings.Fields would also split on a
	// newline or tab, and the word check below must see those bytes.
	words := strings.Split(trimmed, " ")
	if len(words) < 3 || words[0] != "wc" || len(trimmed) > maxCommandBytes {
		return Decision{Reason: ReasonUnsafeChar}
	}
	for _, w := range words {
		if w == "" {
			return Decision{Reason: ReasonUnsafeChar}
		}
	}
	globs := 0
	for _, w := range words[1:] {
		if isWcGlobWord(w) {
			globs++
			continue
		}
		for i := 0; i < len(w); i++ {
			if !safeByte(w[i]) {
				return Decision{Reason: ReasonUnsafeChar}
			}
		}
	}
	if globs == 0 {
		return Decision{Reason: ReasonUnsafeChar}
	}
	// The same argv with each pattern read as a plain name must be a wc call.
	probe := append([]string{"wc"}, words[1:]...)
	for i, w := range probe {
		probe[i] = strings.NewReplacer("*", "x", "?", "x").Replace(w)
	}
	if FamilyOf(probe) != FamilyWc {
		return Decision{Reason: ReasonUnsafeChar}
	}
	quoted, ok := QuoteExecutable(exe)
	if !ok {
		return Decision{Family: FamilyWc, Reason: ReasonBadExecutable}
	}
	argv := strings.Join(words, " ")
	return Decision{
		Rewrite: true,
		Command: quoted + execTail + argv,
		Argv:    argv,
		Family:  FamilyWc,
		Reason:  ReasonAllowlisted,
	}
}

// isWcGlobWord reports whether w is a safe glob operand: safe bytes and * or ?
// only in the last path segment, a literal first byte, and at least one wildcard.
func isWcGlobWord(w string) bool {
	if !strings.ContainsAny(w, "*?") || w == "" {
		return false
	}
	first := w[0]
	if !(first >= 'a' && first <= 'z' || first >= 'A' && first <= 'Z' || first >= '0' && first <= '9' || first == '_' || first == '.') {
		return false
	}
	dir := ""
	if i := strings.LastIndexByte(w, '/'); i >= 0 {
		dir = w[:i]
	}
	if strings.ContainsAny(dir, "*?") {
		return false
	}
	for i := 0; i < len(w); i++ {
		if w[i] != '*' && w[i] != '?' && !safeByte(w[i]) {
			return false
		}
	}
	return true
}
