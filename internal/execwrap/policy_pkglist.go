// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// ════════════════════════════════════════════════════════════════════════════
// DOMAIN: package listings — brew outdated, bun pm ls
// ════════════════════════════════════════════════════════════════════════════

// Package listing families. Each prints what is installed and installs
// nothing. Only the forms below wrap; any other option is refused, so an
// output shape the compressor does not know never runs through compact.
const (
	FamilyBrewOutdated Family = "brew-outdated"
	FamilyBunPmLs      Family = "bun-pm-ls"
)

// brewOutdatedFlags keep the "name (installed) < latest" rows. --json,
// --fetch-HEAD, --debug and every other option are refused.
var brewOutdatedFlags = map[string]bool{
	"-v": true, "--verbose": true, "-q": true, "--quiet": true,
	"--formula": true, "--formulae": true, "--cask": true, "--casks": true,
	"-g": true, "--greedy": true, "--greedy-latest": true, "--greedy-auto-updates": true,
}

// pkgListFamily routes `brew outdated [flags] [names]` and
// `bun pm ls|list [--all]`.
func pkgListFamily(argv []string) Family {
	if len(argv) < 2 {
		return FamilyNone
	}
	switch {
	case argv[0] == "brew" && argv[1] == "outdated":
		for _, a := range argv[2:] {
			if strings.HasPrefix(a, "-") && !brewOutdatedFlags[a] {
				return FamilyNone
			}
		}
		return FamilyBrewOutdated
	case argv[0] == "bun" && argv[1] == "pm" && len(argv) >= 3 && (argv[2] == "ls" || argv[2] == "list"):
		if len(argv) == 3 || (len(argv) == 4 && argv[3] == "--all") {
			return FamilyBunPmLs
		}
	}
	return FamilyNone
}
