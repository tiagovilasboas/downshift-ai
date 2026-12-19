// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// decideWcGlob wraps safe last-segment glob forms of read-only file/search
// commands (`wc`, `du`, `ls`, `grep`, `rg`, `head`, `tail`) and read-only
// `git` pathspec globs (`status`, `diff`, `log`, `show`, `ls-files`, `grep`).
// The shell expands the pattern before downshift runs, and the runner re-checks
// the expanded argv against FamilyOf.
//
// A glob is safe here only because of where it may sit: the wildcard is in the
// last path segment, and the word starts with a literal letter, digit, "_" or
// ".", so no expansion can begin with "-" (option injection) and none can
// reach /dev, /proc or /sys through a wildcard in a directory name or ".."
// climb. For grep and rg, wildcards are allowed only in path operands (never
// in flags, flag values, or the positional pattern). Brackets, braces, tilde
// and every other metacharacter keep the command refused.
//
// `du` alone also accepts a bare `*` operand (when allowBareDuStar is true):
// any name starting with "-" meets duForm at run time.
func decideWcGlob(trimmed, exe string) Decision {
	words, _, family, resolved, ok := parseGlobArgv(trimmed, true)
	if !ok {
		return Decision{Reason: ReasonUnsafeChar}
	}
	quoted, ok := QuoteExecutable(exe)
	if !ok {
		return Decision{Family: family, Reason: ReasonBadExecutable}
	}
	argv := strings.Join(words, " ")
	d := Decision{
		Rewrite: true,
		Command: quoted + execTail + argv,
		Argv:    argv,
		Family:  family,
		Reason:  ReasonAllowlisted,
	}
	if resolved {
		norm, _ := normalizeBinaryPath(words)
		d.Segments = []string{strings.Join(norm, " ")}
	}
	return d
}

// parseGlobArgv validates a safe last-segment glob command and returns its
// words, probed argv (wildcards replaced with "x"), family, whether the binary
// path was normalized, and ok.
func parseGlobArgv(trimmed string, allowBareDuStar bool) (words, probe []string, family Family, resolved, ok bool) {
	trimmed = strings.Trim(trimmed, " ")
	if trimmed == "" || len(trimmed) > maxCommandBytes {
		return nil, nil, FamilyNone, false, false
	}
	// Split on the space byte only: strings.Fields would also split on a
	// newline or tab, and the word check below must see those bytes.
	words = strings.Split(trimmed, " ")
	for _, w := range words {
		if w == "" {
			return nil, nil, FamilyNone, false, false
		}
	}
	if !allSafe(words[0]) {
		return nil, nil, FamilyNone, false, false
	}
	norm, resolved := normalizeBinaryPath(words)
	tool := norm[0]
	need, allowed := globToolNeeds(tool)
	if !allowed || len(words) < need {
		return nil, nil, FamilyNone, false, false
	}
	globs := 0
	for _, w := range words[1:] {
		if isWcGlobWord(w) || (allowBareDuStar && tool == "du" && w == "*") {
			globs++
			continue
		}
		if !allSafe(w) {
			return nil, nil, FamilyNone, false, false
		}
	}
	if globs == 0 || !globArgsValid(tool, norm[1:]) {
		return nil, nil, FamilyNone, false, false
	}
	probe = append([]string{tool}, norm[1:]...)
	for i, w := range probe {
		probe[i] = strings.NewReplacer("*", "x", "?", "x").Replace(w)
	}
	family = FamilyOf(probe)
	if !globFamilyMatches(tool, family, probe) {
		return nil, nil, FamilyNone, false, false
	}
	return words, probe, family, resolved, true
}

func globToolNeeds(tool string) (int, bool) {
	switch tool {
	case "wc", "grep", "rg", "git":
		return 3, true
	case "du", "ls", "head", "tail":
		return 2, true
	default:
		return 0, false
	}
}

func globFamilyMatches(tool string, family Family, probe []string) bool {
	switch tool {
	case "wc":
		return family == FamilyWc
	case "du":
		return family == FamilyDu
	case "ls":
		return family == FamilyLs
	case "grep":
		return family == FamilyGrep
	case "rg":
		return family == FamilyRg || family == FamilyRgFiles
	case "head", "tail":
		return family == FamilyFileRead
	case "git":
		return gitGlobFamilyMatches(family, probe)
	default:
		return false
	}
}

// globArgsValid ensures that for grep and rg, wildcards appear only in path
// operands — never in flags, flag values, or the positional pattern — and for
// git, only in safe read-only pathspecs.
func globArgsValid(tool string, args []string) bool {
	switch tool {
	case "grep":
		return grepGlobArgsValid(args)
	case "rg":
		return rgGlobArgsValid(args)
	case "git":
		return gitGlobArgsValid(args)
	default:
		return true
	}
}

func grepGlobArgsValid(args []string) bool {
	explicit, seenPattern := false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			if strings.ContainsAny(a, "*?") {
				return false
			}
			if strings.HasSuffix(a[1:], "e") {
				if i+1 >= len(args) || strings.ContainsAny(args[i+1], "*?") {
					return false
				}
				explicit = true
				i++
			}
			continue
		}
		if !explicit && !seenPattern {
			if strings.ContainsAny(a, "*?") {
				return false
			}
			seenPattern = true
		}
	}
	return true
}

func rgGlobArgsValid(args []string) bool {
	explicit, isFiles := false, false
	for _, a := range args {
		if a == "--files" {
			isFiles = true
		}
		if a == "-e" || a == "--regexp" || strings.HasPrefix(a, "--regexp=") {
			explicit = true
		}
		if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.HasSuffix(a[1:], "e") {
			explicit = true
		}
	}
	seenPattern := explicit || isFiles
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case strings.HasPrefix(a, "--"):
			if strings.ContainsAny(a, "*?") {
				return false
			}
			name, _, hasVal := strings.Cut(a[2:], "=")
			if !hasVal && inList(rgMatchFlags.longValue, name) {
				if i+1 >= len(args) || strings.ContainsAny(args[i+1], "*?") {
					return false
				}
				i++
			}
		case strings.HasPrefix(a, "-"):
			if strings.ContainsAny(a, "*?") {
				return false
			}
			cluster := a[1:]
			if len(cluster) > 0 && strings.IndexByte(rgMatchFlags.shortValue, cluster[len(cluster)-1]) >= 0 {
				if i+1 >= len(args) || strings.ContainsAny(args[i+1], "*?") {
					return false
				}
				i++
			}
		default:
			if !seenPattern {
				if strings.ContainsAny(a, "*?") {
					return false
				}
				seenPattern = true
			}
		}
	}
	return true
}

// isWcGlobWord reports whether w is a safe glob operand: safe bytes and * or ?
// only in the last path segment, a literal first byte, at least one wildcard,
// and no traversal into /dev, /proc, or /sys.
func isWcGlobWord(w string) bool {
	if !strings.ContainsAny(w, "*?") || w == "" || climbsIntoSpecialTree(w) {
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
