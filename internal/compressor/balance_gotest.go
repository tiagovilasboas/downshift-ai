// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "github.com/tiagovilasboas/downshift-ai/internal/lazyre"

var (
	// reGoTestLocation is an indented "file.go:N:" line of `go test -v`: a
	// t.Log or t.Error line, printed before the "--- " header of its test.
	reGoTestLocation = lazyre.New(`^\s+[^\s:]+\.go:\d+:`)
	reGoTestResult   = lazyre.New(`^\s*--- (PASS|FAIL|SKIP)`)
)

// goFailLocations marks the location lines that belong to a failing test: the
// next "--- " result line below them is a FAIL. go prints them above the
// header, so the "lines after a failure" rule never reaches them.
func goFailLocations(lines []string) []bool {
	mark := make([]bool, len(lines))
	failing := false
	for i := len(lines) - 1; i >= 0; i-- {
		switch l := lines[i]; {
		case reGoTestResult.MatchString(l):
			failing = reKeepLine.MatchString(l) && !reBalanceScaffold.MatchString(l)
		case failing && reGoTestLocation.MatchString(l):
			mark[i] = true
		}
	}
	return mark
}
