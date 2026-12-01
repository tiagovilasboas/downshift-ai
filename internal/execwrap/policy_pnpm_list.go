// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// FamilyPnpmList is `pnpm list` / `pnpm ls`: the dependency tree.
const FamilyPnpmList Family = "pnpm-list"

// pnpmListFlags keep the tree's text shape. --json, --parseable, --long and
// every other flag change it, so the run is not wrapped.
var pnpmListFlags = map[string]bool{
	"--prod": true, "-P": true, "--dev": true, "-D": true, "--no-optional": true,
	"-r": true, "--recursive": true,
}

// pnpmListFamily routes `pnpm list|ls [--depth N] [flags] [pkg...]`.
func pnpmListFamily(argv []string) Family {
	if len(argv) < 2 || argv[0] != "pnpm" || (argv[1] != "list" && argv[1] != "ls") {
		return FamilyNone
	}
	for i := 2; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "--depth" && i+1 < len(argv):
			i++
		case strings.HasPrefix(a, "--depth="), pnpmListFlags[a]:
		case strings.HasPrefix(a, "-"):
			return FamilyNone
		}
	}
	return FamilyPnpmList
}
