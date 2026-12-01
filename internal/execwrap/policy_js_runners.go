// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// runnerTools are the families a package-manager runner may wrap. Only these
// JS tools are reached through `pnpm exec`, `yarn` or `bunx`; a runner never reaches
// git, a shell or any other family.
var runnerTools = map[Family]bool{
	FamilyVitest: true, FamilyJest: true, FamilyPlaywright: true, FamilyCypress: true,
	FamilyTSC: true, FamilyNextBuild: true, FamilyNgTest: true, FamilyNgBuild: true, FamilyESLint: true, FamilyPrettier: true, FamilyBiome: true,
}

// runnerFamily detects `pnpm exec <tool> ...`, `yarn <tool> ...` and
// `bunx <tool> ...`, where the tool is an allowlisted JS tool. The wrapped command still runs the package
// manager, which runs the tool, so the output keeps the tool's own shape.
// A runner whose tool is itself a package manager is refused.
func runnerFamily(argv []string) Family {
	var tool []string
	switch {
	case len(argv) >= 3 && argv[0] == "pnpm" && argv[1] == "exec":
		tool = argv[2:]
	case len(argv) >= 2 && (argv[0] == "yarn" || argv[0] == "bunx"):
		tool = argv[1:]
	default:
		return FamilyNone
	}
	switch tool[0] {
	case "pnpm", "yarn", "npm", "bun":
		return FamilyNone
	}
	if family := FamilyOf(tool); runnerTools[family] {
		return family
	}
	return FamilyNone
}
