// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// Angular CLI families.
const (
	// FamilyNgTest is `ng test` with watch off (Karma prints one run and exits).
	FamilyNgTest Family = "ng-test"
	// FamilyNgBuild is `ng build` without --watch.
	FamilyNgBuild Family = "ng-build"
)

// ngFamily detects `ng test` and `ng build`, bare or through npx. `ng test`
// watches by default and never exits, so it wraps only with --watch=false or
// --no-watch; `ng build --watch` never exits and runs raw.
func ngFamily(argv []string) Family {
	if len(argv) > 0 && argv[0] == "npx" {
		argv = argv[1:]
	}
	if len(argv) < 2 || argv[0] != "ng" {
		return FamilyNone
	}
	args := argv[2:]
	switch argv[1] {
	case "test", "t":
		if ngFlagSet(args, "--watch=false", "--no-watch") && !ngFlagSet(args, "--watch", "--watch=true") {
			return FamilyNgTest
		}
	case "build", "b":
		if !ngFlagSet(args, "--watch", "--watch=true") {
			return FamilyNgBuild
		}
	}
	return FamilyNone
}

// ngFlagSet reports whether any of flags appears in args exactly.
func ngFlagSet(args []string, flags ...string) bool {
	for _, a := range args {
		for _, f := range flags {
			if a == f {
				return true
			}
		}
	}
	return false
}
