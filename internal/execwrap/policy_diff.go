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

// diffFamily routes `diff` with exactly two operands, unified or plain (the
// plain form runs as unified, see diffRunArgs). Any other flag (a context or
// side-by-side format, -U N, --from-file, -x), a "-" operand (stdin) or a
// third operand is not wrapped.
func diffFamily(argv []string) Family {
	if len(argv) < 3 || argv[0] != "diff" {
		return FamilyNone
	}
	operands := 0
	for _, a := range argv[1:] {
		switch {
		case a == "-":
			return FamilyNone
		case strings.HasPrefix(a, "--"):
			if !diffLongFlags[a] {
				return FamilyNone
			}
		case strings.HasPrefix(a, "-"):
			if strings.Trim(a[1:], diffShortFlags) != "" {
				return FamilyNone
			}
		default:
			operands++
		}
	}
	if operands != 2 {
		return FamilyNone
	}
	return FamilyDiff
}

// programArgs is the argument list the program of family runs with.
func programArgs(family Family, argv []string) []string {
	if family == FamilyDiff {
		return diffRunArgs(argv)
	}
	return argv
}

// diffRunArgs is the argument list diff runs with. A plain two-operand diff
// ("NcM", "<", ">" lines) runs as `diff -U0`: unified output with no context
// carries exactly the changed lines the plain form shows (plain has no context
// either), and diff exits the same way (0 same, 1 differ, 2 trouble). Plain
// `-u` would add three context lines per hunk, which made a small diff 22%
// larger than the plain one (4404 -> 5387 bytes) because the compactor only
// trims context beyond its own two lines. Only the argv given to the program
// changes; the exit code stays the program's own.
func diffRunArgs(argv []string) []string {
	for _, a := range argv[1:] {
		if a == "--unified" || (strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.Contains(a, "u")) {
			return argv
		}
	}
	return append([]string{argv[0], "-U0"}, argv[1:]...)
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

// CleanExit is cleanExitFor for callers that judge a finished run.
func CleanExit(family Family, exitCode int) int { return cleanExitFor(family, exitCode) }

// Failed reports whether the run ended in a failure: a non-zero exit that is
// not the command's answer (answerExitCodes).
func (r Result) Failed() bool { return cleanExitFor(r.Family, r.ExitCode) != 0 }
