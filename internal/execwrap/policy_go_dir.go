// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// goSubcommand strips an optional single leading `-C <dir>` or `-C=<dir>`
// after "go" (Go 1.20+ requires -C to be first and accept one directory) and
// returns the subcommand and its remaining arguments.
func goSubcommand(argv []string) (string, []string, bool) {
	if len(argv) < 2 || argv[0] != "go" {
		return "", nil, false
	}
	rest := argv[1:]
	if rest[0] == "-C" {
		if len(rest) < 3 || !safeGoDir(rest[1]) {
			return "", nil, false
		}
		rest = rest[2:]
	} else if dir, cut := strings.CutPrefix(rest[0], "-C="); cut {
		if !safeGoDir(dir) {
			return "", nil, false
		}
		rest = rest[1:]
	}
	if len(rest) == 0 || rest[0] == "" || strings.HasPrefix(rest[0], "-") {
		return "", nil, false
	}
	return rest[0], rest[1:], true
}

func safeGoDir(dir string) bool {
	return dir != "" && !strings.HasPrefix(dir, "-") && allSafe(dir)
}

func goVersionReadArgs(argv []string) bool {
	sub, _, ok := goSubcommand(argv)
	return ok && sub == "version"
}

// goDocReadArgs excludes `go tool` (which builds and runs programs) and -http
// (which runs pkgsite).
func goDocReadArgs(argv []string) bool {
	sub, args, ok := goSubcommand(argv)
	return ok && sub == "doc" && !namesFlag(args, "http")
}

func goEnvReadArgs(argv []string) bool {
	sub, args, ok := goSubcommand(argv)
	return ok && sub == "env" && !namesFlag(args, "w", "u")
}

func goListReadArgs(argv []string) bool {
	sub, args, ok := goSubcommand(argv)
	return ok && sub == "list" && !namesFlag(args, goListWriteFlags...)
}
