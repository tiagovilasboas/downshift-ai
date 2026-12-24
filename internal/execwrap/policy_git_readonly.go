// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

var (
	// gitFetchValueFlags take the next word as their value.
	gitFetchValueFlags = map[string]bool{
		"--depth": true, "--deepen": true, "--shallow-since": true, "--shallow-exclude": true,
		"-j": true, "--jobs": true, "-o": true, "--server-option": true, "--negotiation-tip": true,
	}
	// gitBuiltInSchemes are the URL schemes git fetches with no extra helper.
	gitBuiltInSchemes = map[string]bool{
		"https": true, "http": true, "ssh": true, "git": true, "file": true,
		"git+ssh": true, "ssh+git": true, "ftp": true, "ftps": true,
	}
)

// gitGrepBareFlags are the short flags of git grep that take no value.
const gitGrepBareFlags = "aEFGHILPWchilnopqrvwz"

// gitSubcommand strips leading `-C <dir>` pairs after "git" (matching
// gitFamilyOf) and returns the subcommand and its arguments.
func gitSubcommand(argv []string) (string, []string, bool) {
	if len(argv) < 2 || argv[0] != "git" {
		return "", nil, false
	}
	rest := argv[1:]
	for len(rest) >= 2 && rest[0] == "-C" {
		dir := rest[1]
		if dir == "" || strings.HasPrefix(dir, "-") || !allSafe(dir) {
			return "", nil, false
		}
		rest = rest[2:]
	}
	if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
		return "", nil, false
	}
	return rest[0], rest[1:], true
}

func gitReadArgs(argv []string) bool {
	_, args, ok := gitSubcommand(argv)
	return ok && !namesFlag(args, gitWriteFlags...)
}

func gitFetchReadArgs(argv []string) bool {
	_, args, ok := gitSubcommand(argv)
	if !ok || namesFlag(args, gitWriteFlags...) || namesFlag(args, gitFetchUnsafeFlags...) || abbreviatesFlag(args, gitFetchUnsafeFlags...) {
		return false
	}
	repository, optionsEnded := true, false // the first word that is no flag is the repository, later ones are refspecs
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-" || a == "--end-of-options" || (optionsEnded && strings.HasPrefix(a, "-")):
			return false // a dash word git reads as the repository
		case a == "--":
			optionsEnded = true
			continue
		case strings.HasPrefix(a, "-"):
			if !strings.HasPrefix(a, "--") && strings.ContainsAny(a[1:], "cfpPu") {
				return false
			}
			if gitFetchValueFlags[a] {
				i++
			}
			continue
		}
		if strings.Contains(a, ":") && (!repository || !gitBuiltInAddress(a)) {
			return false // src:dst writes a local ref
		}
		repository = false
	}
	return true
}

// gitBuiltInAddress reports whether a word with a ":" is an address git reads
// by itself: a URL of a built-in scheme or user@host:path. <helper>::<address>
// and any other <scheme>:// run the program git-remote-<name>. host:path with no
// user is an address too, but looks the same as a src:dst whose repository was
// left out, so it is refused.
func gitBuiltInAddress(a string) bool {
	if scheme, _, ok := strings.Cut(a, "://"); ok {
		return gitBuiltInSchemes[scheme]
	}
	return strings.Contains(a, "@") && !strings.Contains(a, "::")
}

func gitTagReadArgs(argv []string) bool {
	_, args, ok := gitSubcommand(argv)
	if !ok {
		return false
	}
	if len(args) == 0 {
		return true
	}
	explicitList, hasListFlag := false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, _, hasEq := strings.Cut(a, "=")
		switch {
		case a == "-l" || a == "--list":
			explicitList, hasListFlag = true, true
		case a == "-n" || (strings.HasPrefix(a, "-n") && strings.TrimLeft(a[2:], "0123456789") == ""):
			hasListFlag = true
		case a == "--sort" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "--"):
			hasListFlag = true
			i++
		case strings.HasPrefix(a, "--sort="):
			hasListFlag = true
		case gitTagFilterFlags[name]:
			hasListFlag = true
			if !hasEq && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
			}
		case strings.HasPrefix(a, "-") || !explicitList:
			return false
		}
	}
	return hasListFlag
}

// gitConfigReadArgs wants the read flag before the first name: git reads no
// options after it, so in `git config KEY VALUE --get` the flag is only a value
// pattern and the command writes KEY.
func gitConfigReadArgs(argv []string) bool {
	sub, args, ok := gitSubcommand(argv)
	if !ok || sub != "config" {
		return false
	}
	hasRead, named := false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case !strings.HasPrefix(a, "-"):
			named = true
		case named:
			return false
		case gitConfigReadFlags[a]:
			hasRead = true
		case gitConfigSafeFlags[a]:
		case (a == "--type" || a == "--default") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-"):
			i++
		case strings.HasPrefix(a, "--type=") || strings.HasPrefix(a, "--default="):
		default:
			return false
		}
	}
	return hasRead
}

// gitGrepReadArgs reads the words before the "--" that ends the options. A "--"
// after a flag that can take a value may be that value, and git then still
// takes options after it, so only one after a plain word or after flags of
// gitGrepBareFlags ends them.
func gitGrepReadArgs(argv []string) bool {
	sub, args, ok := gitSubcommand(argv)
	for i, a := range args {
		if a == "--" && (i == 0 || !strings.HasPrefix(args[i-1], "-") || strings.Trim(args[i-1][1:], gitGrepBareFlags) == "") {
			args = args[:i]
			break
		}
	}
	if !ok || sub != "grep" || namesFlag(args, gitWriteFlags...) || namesFlag(args, "O") {
		return false
	}
	for _, a := range args {
		if name, _, _ := strings.Cut(strings.TrimPrefix(a, "--"), "="); strings.HasPrefix(a, "--") {
			// Reject unambiguous git long-option prefixes of pager/write flags (keep --text).
			if name != "" && (strings.HasPrefix("open-files-in-pager", name) || (len(name) >= 2 && strings.HasPrefix("output", name)) ||
				(len(name) >= 5 && (strings.HasPrefix("ext-diff", name) || strings.HasPrefix("textconv", name)))) {
				return false
			}
		} else if strings.HasPrefix(a, "-") && strings.ContainsRune(a[1:], 'O') {
			return false
		}
	}
	return true
}

// abbreviatesFlag reports whether a word is a long option that starts one of
// the names, alone or followed by "=value": git fetch takes any unambiguous
// prefix of a long option for the option itself. git grep has its own check. The
// other read subcommands refuse a prefix of gitWriteFlags, except git diff
// --no-index, where it adds nothing (git 2.50: --outp is ambiguous, --ext-d is
// the default).
func abbreviatesFlag(words []string, names ...string) bool {
	for _, w := range words {
		long, isLong := strings.CutPrefix(w, "--")
		prefix, _, _ := strings.Cut(long, "=")
		if !isLong || prefix == "" {
			continue
		}
		for _, n := range names {
			if strings.HasPrefix(n, prefix) {
				return true
			}
		}
	}
	return false
}
