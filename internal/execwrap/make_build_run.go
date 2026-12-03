// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// makeInfoLongFlags print instead of build: a dry run, the database, the
// version, a question or the help. GNU make takes any unambiguous prefix of a
// long option, so a prefix of one of these is refused too.
var makeInfoLongFlags = []string{"just-print", "dry-run", "recon", "print-data-base", "version", "question", "help"}

// makeInfoShortFlags are the same options as short letters (-h is help).
const makeInfoShortFlags = "npqvh"

// makeValueShortFlags take a value, attached (-Cdir) or as the next word; the
// letters after one are that value, not flags.
const makeValueShortFlags = "CfIjloWOE"

// makeInfoTarget names a target that reports instead of building.
var makeInfoTarget = lazyre.New(`^(help|list|targets|vars?|info|version|usage)$|^(print|show)`)

// makeBuildRun reports whether a make argv is a plain build, the only run
// whose success the make digest may fold. A dry run, a print of the database,
// a version or help request, or a target such as help, print-X or
// show-config prints what the user asked to read, so it is refused. Any word
// that is not a flag (a target, a variable, a flag's value) is checked as a
// target: a refusal only keeps the output as it was.
func makeBuildRun(argv []string) bool {
	if len(argv) == 0 {
		return false
	}
	opts := true
	for _, a := range argv[1:] {
		switch {
		case opts && a == "--":
			opts = false
		case opts && strings.HasPrefix(a, "--"):
			if makeInfoLong(strings.SplitN(a[2:], "=", 2)[0]) {
				return false
			}
		case opts && strings.HasPrefix(a, "-") && len(a) > 1:
			if makeInfoShort(a[1:]) {
				return false
			}
		case makeInfoTarget.MatchString(strings.ToLower(a)):
			return false
		}
	}
	return true
}

// makeInfoLong reports whether a long option name (without "--" and value)
// is one of makeInfoLongFlags or a prefix of one.
func makeInfoLong(name string) bool {
	if name == "" {
		return false
	}
	for _, f := range makeInfoLongFlags {
		if strings.HasPrefix(f, name) {
			return true
		}
	}
	return false
}

// makeInfoShort reports whether a short flag group (-np, -kq) holds an info
// letter before a letter that takes a value.
func makeInfoShort(letters string) bool {
	for _, c := range letters {
		if strings.ContainsRune(makeValueShortFlags, c) {
			return false
		}
		if strings.ContainsRune(makeInfoShortFlags, c) {
			return true
		}
	}
	return false
}
