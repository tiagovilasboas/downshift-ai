// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// FamilyGtLog is Graphite's `gt log` stack graph.
const FamilyGtLog Family = "gt-log"

// gtPassthrough names the git subcommands Graphite does not own, so `gt <sub>`
// runs `git <sub>` after a two-line preamble the compressor drops.
var gtPassthrough = map[string]bool{"status": true, "diff": true}

// gtLogFlags are the `gt log` flags that keep the graph's shape.
var gtLogFlags = map[string]bool{"--stack": true, "-s": true, "--reverse": true, "-r": true, "--all": true, "-a": true, "--no-interactive": true}

// gtFamily routes a Graphite command: `gt log` (with flags from gtLogFlags
// only) and the read-only pass-throughs to git. Every other gt command
// (create, submit, sync, restack, checkout, ...) is not wrapped.
func gtFamily(argv []string) Family {
	if len(argv) < 2 || argv[0] != "gt" {
		return FamilyNone
	}
	if gtPassthrough[argv[1]] {
		return gitFamilyOf(argv[1:])
	}
	if argv[1] != "log" {
		return FamilyNone
	}
	for _, a := range argv[2:] {
		if !gtLogFlags[a] {
			return FamilyNone
		}
	}
	return FamilyGtLog
}
