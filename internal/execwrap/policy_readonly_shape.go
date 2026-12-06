// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// readOnlyPlain checks a single safe-byte command with no leading env
// assignments.
func readOnlyPlain(trimmed string) bool {
	assigns, argv := splitEnvAssignments(strings.Fields(trimmed))
	if len(assigns) > 0 || len(argv) == 0 {
		return false
	}
	return readOnlyArgv(argv)
}

// readOnlyArgv reports whether a parsed single-command argv belongs to a
// read-only family and passes that family's read-only check.
func readOnlyArgv(argv []string) bool {
	if len(argv) == 0 {
		return false
	}
	norm, _ := normalizeBinaryPath(argv)
	if _, isExec := containerExecWords(norm); isExec {
		return false
	}
	check, ok := readOnlyFamilies[FamilyOf(norm)]
	return ok && check(norm)
}

// readOnlyShaped checks a single read-only command wrapped only in provably
// read-only shell forms: optional `cd <safe-dir> &&`, optional `2>&1` or
// `2>/dev/null`, optional safe read-only pipe stages (`head`/`tail`/`grep`/
// `rg`/`sort`/`uniq`/`wc`/`cut`/`cat`/`tr`), and safe quoted words, git
// revision suffixes, or safe last-segment globs. Any `$`, backtick, newline,
// write redirect, `||`, `;`, background `&`, or env assignment is refused.
func readOnlyShaped(trimmed string) bool {
	if strings.ContainsAny(trimmed, "$`\n\r") {
		return false
	}
	rest := trimmed
	if _, _, after, _, ok := cdPrefixDetail(rest); ok {
		rest = after
	}
	rest, suffix, _, _, ok := pipeSuffix(rest)
	if !ok {
		return false
	}
	hasMerge := strings.HasPrefix(suffix, stderrDup)
	core, redirKind, redirOK := extractStderrRedirect(rest)
	if !redirOK || (hasMerge && redirKind != redirNone) {
		return false
	}
	core = strings.Trim(core, " ")
	if core == "" {
		return false
	}
	if allSafe(core) {
		return readOnlyPlain(core)
	}
	if readOnlyGlob(core) {
		return true
	}
	return readOnlyQuoted(core)
}

// readOnlyGlob checks a single command using safe last-segment globs (literal
// first byte [a-zA-Z0-9_.], never bare `*`) against readOnlyArgv.
func readOnlyGlob(core string) bool {
	_, probe, _, _, ok := parseGlobArgv(core, false)
	return ok && readOnlyArgv(probe)
}

// readOnlyQuoted checks a single command with safe quotes (and git revision
// suffixes) against readOnlyArgv. Leading env assignments are refused.
func readOnlyQuoted(core string) bool {
	words, bad := lexQuoted(core)
	if bad >= 0 {
		words, bad = lexWords(core, true)
	}
	if bad >= 0 || len(words) == 0 || !words[0].plain {
		return false
	}
	if n, at := plainAssignments(words); n > 0 || at >= 0 {
		return false
	}
	argv := make([]string, len(words))
	for i, w := range words {
		argv[i] = w.text
	}
	norm, _ := normalizeBinaryPath(argv)
	if !refWordsAreGitArgs(norm, words, 0) {
		return false
	}
	return readOnlyArgv(argv)
}
