// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// pythonRunnerTools are the families `poetry run`, `uv run` and `pdm run` may
// wrap: test runners and linters that print the same output through the
// project's virtualenv. A runner never reaches a shell, git or another family.
var pythonRunnerTools = map[Family]bool{
	FamilyPytest: true, FamilyRuff: true, FamilyMypy: true, FamilyBlack: true,
	FamilyPyright: true, FamilyPylint: true, FamilyBandit: true,
}

// pythonRunnerFamily detects `poetry run <tool> ...`, `uv run <tool> ...` and
// `pdm run <tool> ...` with no runner option, where the tool's own command line
// is a family above, so its own refusals apply. Any other `run` keeps the
// runner's generic family (FamilyPoetry, FamilyUvRun, FamilyPdm).
func pythonRunnerFamily(argv []string) Family {
	if len(argv) < 3 || argv[1] != "run" {
		return FamilyNone
	}
	switch argv[0] {
	case "poetry", "uv", "pdm":
	default:
		return FamilyNone
	}
	if family := FamilyOf(argv[2:]); pythonRunnerTools[family] {
		return family
	}
	return FamilyNone
}
