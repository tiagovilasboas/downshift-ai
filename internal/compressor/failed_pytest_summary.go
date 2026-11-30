// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// Helpers for the short test summary of a failed pytest run.

// hasPytestSummaryEntry reports whether a short test summary holds an outcome
// line; without one (only the "stopping after" notice) its heading is cut.
func hasPytestSummaryEntry(lines []string) bool {
	for _, l := range lines {
		if rePytestSummaryEntry.MatchString(l) {
			return true
		}
	}
	return false
}

// isPytestDuplicateFailure reports whether nodeid refers to a test already shown in FAILURES.
func isPytestDuplicateFailure(nodeid string, failedTests map[string]bool) bool {
	if len(failedTests) == 0 {
		return false
	}
	if failedTests[nodeid] {
		return true
	}
	parts := strings.Split(nodeid, "::")
	last := parts[len(parts)-1]
	if failedTests[last] {
		return true
	}
	if idx := strings.Index(last, "["); idx != -1 && failedTests[last[:idx]] {
		return true
	}
	return false
}
