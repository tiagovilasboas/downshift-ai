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

// pytestFailedNames lists the names of the "___ name ___" headers in tail, with
// the parameter-free and the last dotted form of each.
func pytestFailedNames(tail []string) map[string]bool {
	failedTests := map[string]bool{}
	for _, l := range tail {
		if m := rePytestTestHeader.FindStringSubmatch(l); m != nil {
			name := strings.TrimSpace(m[1])
			failedTests[name] = true
			if idx := strings.Index(name, "["); idx != -1 {
				failedTests[name[:idx]] = true
			}
			if parts := strings.Split(name, "."); len(parts) > 1 {
				failedTests[parts[len(parts)-1]] = true
			}
		}
	}
	return failedTests
}

// dropShownFailedLines cuts the -v "nodeid FAILED" lines whose test the
// FAILURES section shows under its own header; the header and the location
// line name it already.
func dropShownFailedLines(lines []string, failed map[string]bool) []string {
	out := lines[:0]
	for _, l := range lines {
		if nodeid, ok := strings.CutSuffix(l, " FAILED"); ok && !strings.Contains(nodeid, " ") && isPytestDuplicateFailure(nodeid, failed) {
			continue
		}
		out = append(out, l)
	}
	return out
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

// pytestHasFailedSummary reports whether the short test summary lists a FAILED
// node id; only then a -v "nodeid FAILED" line is a repeat.
func pytestHasFailedSummary(tail []string) bool {
	for _, l := range tail {
		if rePytestSummaryFailed.MatchString(l) {
			return true
		}
	}
	return false
}
