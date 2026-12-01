// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// FamilyDiff is `diff` in unified form (`diff -u a b`, `diff -ru dirA dirB`).
const FamilyDiff Family = "diff"

// diffLongFlags are the long options that keep the unified shape and read
// nothing but the two operands.
var diffLongFlags = map[string]bool{
	"--unified": true, "--recursive": true, "--new-file": true, "--ignore-all-space": true,
	"--ignore-space-change": true, "--ignore-blank-lines": true, "--ignore-case": true, "--text": true,
}

// diffShortFlags are the letters a short flag cluster may hold (-u, -r, -N,
// -w, -b, -B, -i, -a); "u" must be among the flags.
const diffShortFlags = "urNwbBia"

// diffFamily routes `diff` with a unified flag and exactly two operands. Any
// other flag (a context or side-by-side format, -U N, --from-file, -x), a
// "-" operand (stdin) or a third operand is not wrapped.
func diffFamily(argv []string) Family {
	if len(argv) < 3 || argv[0] != "diff" {
		return FamilyNone
	}
	unified := false
	operands := 0
	for _, a := range argv[1:] {
		switch {
		case a == "-":
			return FamilyNone
		case strings.HasPrefix(a, "--"):
			if !diffLongFlags[a] {
				return FamilyNone
			}
			unified = unified || a == "--unified"
		case strings.HasPrefix(a, "-"):
			if strings.Trim(a[1:], diffShortFlags) != "" {
				return FamilyNone
			}
			unified = unified || strings.Contains(a, "u")
		default:
			operands++
		}
	}
	if !unified || operands != 2 {
		return FamilyNone
	}
	return FamilyDiff
}

// answerExitCodes names, per family, the non-zero exit that is the command's
// answer rather than a failure: diff exits 1 when the files differ. The gate
// reads such a run as clean; the exit code it returns stays the real one.
var answerExitCodes = map[Family]int{FamilyDiff: 1}

// cleanExitFor is exitCode as the gate judges it for family.
func cleanExitFor(family Family, exitCode int) int {
	if code, ok := answerExitCodes[family]; ok && code == exitCode {
		return 0
	}
	return exitCode
}
