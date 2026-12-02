// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Pytest failed runs, read from the default dot progress and from -v. A run is
// split at its first section that is kept: "=== FAILURES ===", "=== ERRORS ===",
// "=== warnings summary ===" or "=== short test summary info ===".
// A run with none of them (--tb=no without -r, for instance) is split at its
// final summary line. In failure blocks, non-error body lines are stripped while
// preserving the test header, error lines, and file:line locations. The
// FAILED lines of the short test summary stay: they carry the node id to rerun.
// Before the split, passing dots (including on mixed progress lines)
// and -v PASSED lines are counted and cut.
//
// The session header (banner, platform, rootdir, cachedir, plugins, configfile,
// collected N items), every progress line and the -v PASSED, SKIPPED and XFAIL
// lines are cut. The closing summary line becomes the lead line
// "Pytest: 1 failed, 40 passed". A line the grammar does not know
// before the first kept section (a collection error, INTERNALERROR, a plugin
// banner) keeps the whole run raw.

// pytestSummaryBanner heads the kept short test summary only when captured
// output comes right before it, where a FAILED line could read as printed
// output. Elsewhere the summary's outcome lines name themselves.
const pytestSummaryBanner = "== short test summary info =="

var (
	// rePytestSplitHeading opens the first section kept.
	rePytestSplitHeading = lazyre.New(`^=+ (?:FAILURES|ERRORS|warnings summary|short test summary info) =+$`)
	// rePytestSectionHeading is any "=== title ===" line.
	rePytestSectionHeading = lazyre.New(`^=+ (.+?) =+$`)
	// rePytestFinalLine is the closing summary: "=== 1 failed, 24 passed in 0.48s ===" or "-q" form "1 failed, 24 passed in 0.48s".
	rePytestFinalLine = lazyre.New(`^(?:=+ )?.*\b(?:failed|errors?)\b.* in .+`)
	// rePytestProgressLine: the outcome letters of a progress line, with its path and percentage.
	rePytestProgressLine = lazyre.New(`^(?:` + pytestPathChars + `\.py )?([.sFExX]+)(?: +\[ *\d+%\])?$`)
	// rePytestVerboseLine is a -v line: nodeid, outcome, percentage.
	rePytestVerboseLine = lazyre.New(`^\S+::\S.* (PASSED|FAILED|ERROR|SKIPPED|XFAIL|XPASS)(?: \(.*\))?(?: +\[ *\d+%\])?$`)
	// rePytestClosing is the closing summary with its decoration, in the "=== ... ===" and the -q form.
	rePytestClosing = lazyre.New(`^(?:=+ )?(\d+ [A-Za-z]+(?:, \d+ [A-Za-z]+)* in \d+(?:\.\d+)?s(?: \(\d+:\d{2}:\d{2}\))?)(?: =+)?$`)
	// rePytestCollecting is the -v collection line: "collecting ... collected 41 items".
	rePytestCollecting = lazyre.New(`^collecting \.\.\. collected \d+ items?(?: / \d+ deselected)?$`)
	// rePytestSummaryEntry is an outcome line of the short test summary.
	rePytestSummaryEntry = lazyre.New(`^(?:FAILED|ERROR|SKIPPED|XFAIL|XPASS|PASSED)\b`)
	// rePytestSourceLine is the failing source line of a traceback: "> assert total == 43".
	rePytestSourceLine = lazyre.New(`^>(?: .*)?$`)
	// rePytestSummaryPassed is a PASSED line of the short test summary (-rA or -rP).
	rePytestSummaryPassed = lazyre.New(`^PASSED \S.*$`)
	// rePytestSummaryFailed matches a FAILED line in short test summary info.
	rePytestSummaryFailed = lazyre.New(`^FAILED\s+(\S+?)(?:\s+-\s+.*)?$`)
	// rePytestTestHeader matches the test header inside FAILURES: "___ test_name ___".
	rePytestTestHeader = lazyre.New(`^_{3,}\s*(.*?)\s*_{3,}$`)
	// rePytestErrorLine matches an error or assertion line inside a failure block.
	rePytestErrorLine = lazyre.New(`^E(?:\s.*)?$`)
	// rePytestFileLine matches a file:line: message inside a failure block.
	rePytestFileLine = lazyre.New(`^\S+:\d+: .*$`)
	// rePytestCapturedHeader matches standard pytest captured output section delimiters.
	rePytestCapturedHeader = lazyre.New(`^--+\s+Captured\s+(?:stdout|stderr|log)\s+.*?--+$`)
	// rePytestVerbosePad is the padding and percentage that close a -v line.
	rePytestVerbosePad = lazyre.New(` +\[ *\d+%\]$`)
	// rePytestStopping is the "-x" notice, cut: the lead line holds the counts.
	rePytestStopping = lazyre.New(`^!+ (stopping after \d+ failures?) !+$`)
	// rePytestFrameSeparator divides the frames of a traceback: "_ _ _ _ _ _ ",
	// which pytest prints with a trailing space.
	rePytestFrameSeparator = lazyre.New(`^_(?: _)+ ?$`)
)

// compactFailedPytest cuts the session header, the progress and the passing
// tests of a failed pytest run and leads with one summary line. The reason is
// non-empty when the run stays raw.
func compactFailedPytest(text string) (string, string) {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	sep := pytestFailureSplit(lines)
	if sep < 0 {
		return "", "pytest_failed_run_no_failure_section"
	}
	tail := lines[sep:]
	if !hasPytestFinalLine(tail) {
		return "", "pytest_failed_run_missing_summary"
	}
	kept, reason := cutPassingPytest(lines[:sep])
	if reason != "" {
		return "", reason
	}
	tailKept, _ := compactPytestTail(tail)
	if pytestHasFailedSummary(tail) {
		kept = dropShownFailedLines(kept, pytestFailedNames(tail))
	}
	lead := "Pytest: "
	if n := len(tailKept); n > 0 {
		if m := rePytestClosing.FindStringSubmatch(tailKept[n-1]); m != nil {
			// The duration is noise for the model; the stored copy keeps it.
			counts, _, _ := strings.Cut(m[1], " in ")
			lead += counts
			tailKept = tailKept[:n-1]
		} else {
			return "", "pytest_failed_run_missing_summary"
		}
	}
	var b strings.Builder
	b.WriteString(lead + "\n")
	for _, l := range append(kept, tailKept...) {
		b.WriteString(l + "\n")
	}
	if b.Len() >= len(text) {
		return "", "pytest_failed_run_no_gain"
	}
	return b.String(), ""
}

// pytestFailureSplit returns the index of the first section kept, or of
// the final summary line when the run printed no such section, or -1.
func pytestFailureSplit(lines []string) int {
	for i, l := range lines {
		if rePytestSplitHeading.MatchString(l) {
			return i
		}
	}
	for i, l := range lines {
		if rePytestFinalLine.MatchString(l) {
			return i
		}
	}
	return -1
}

// hasPytestFinalLine reports whether the kept part ends in a summary that
// counts failures or errors.
func hasPytestFinalLine(tail []string) bool {
	for _, l := range tail {
		if rePytestFinalLine.MatchString(l) {
			return true
		}
	}
	return false
}

// cutPassingPytest reads the lines before the split against the closed
// grammar. It cuts the session header, every progress line and the passing,
// skipped and xfail -v lines; it keeps the FAILED, ERROR and XPASS -v lines.
// A line outside the grammar keeps the run raw.
func cutPassingPytest(lines []string) (kept []string, reason string) {
	for _, l := range lines {
		if rePytestProgressLine.MatchString(l) {
			continue
		}
		if m := rePytestVerboseLine.FindStringSubmatch(l); m != nil {
			if m[1] == "PASSED" || m[1] == "SKIPPED" || m[1] == "XFAIL" {
				continue
			}
			kept = append(kept, rePytestVerbosePad.ReplaceAllString(l, ""))
			continue
		}
		if strings.TrimSpace(l) == "" || rePytestPlainLine.MatchString(l) || rePytestCollecting.MatchString(l) {
			continue
		}
		return nil, "pytest_failed_run_unrecognized_line_preserved"
	}
	return kept, ""
}

// compactPytestTail processes the tail of a pytest failed run. It strips non-error
// body lines from failure blocks and keeps the short test summary with its FAILED node ids.
func compactPytestTail(tail []string) (kept []string, passed int) {
	failedTests := pytestFailedNames(tail)

	inSection := ""
	inFailBlock := false
	inCaptured := false
	frameStart := 0
	var frame pytestFrame
	var summaryLines []string
	summaryAfterCaptured := false

	flushSummary := func() {
		if len(summaryLines) > 0 {
			if summaryAfterCaptured && hasPytestSummaryEntry(summaryLines) {
				kept = append(kept, pytestSummaryBanner)
			}
			kept = append(kept, summaryLines...)
			summaryLines = nil
		}
	}

	for i, l := range tail {
		if rePytestStopping.MatchString(l) {
			// The -x notice only repeats the counts of the lead line.
			continue
		}
		if rePytestFinalLine.MatchString(l) {
			flushSummary()
			inSection = ""
			inFailBlock = false
			kept = append(kept, l)
			continue
		}
		if m := rePytestSectionHeading.FindStringSubmatch(l); m != nil {
			flushSummary()
			inSection = m[1]
			summaryAfterCaptured = inSection == "short test summary info" && inCaptured
			inFailBlock = false
			inCaptured = false
			// The FAILURES rule is decoration once a "___ test ___" header
			// follows; ERRORS (collection) keeps its heading and its body.
			if inSection != "short test summary info" && !(inSection == "FAILURES" && len(failedTests) > 0) {
				kept = append(kept, l)
			}
			continue
		}

		if inSection == "ERRORS" {
			kept = append(kept, l)
			continue
		}
		if inSection == "FAILURES" {
			if m := rePytestTestHeader.FindStringSubmatch(l); m != nil {
				inFailBlock = true
				inCaptured = false
				kept = append(kept, "_ "+strings.TrimSpace(m[1])+" _")
				frameStart = len(kept)
				frame = pytestFrame{}
				continue
			}
			if inFailBlock {
				if rePytestCapturedHeader.MatchString(l) {
					inCaptured = true
					kept = append(kept, pytestCapturedHeading(l))
					continue
				}
				if inCaptured {
					kept = append(kept, l)
					continue
				}
				if rePytestFrameSeparator.MatchString(l) {
					// An outer frame keeps its file:line, not its source.
					kept = append(kept[:frameStart], outerFrameFacts(kept[frameStart:])...)
					frameStart = len(kept)
					frame = pytestFrame{}
					continue
				}
				if rePytestErrorLine.MatchString(l) {
					next := ""
					if i+1 < len(tail) {
						next = tail[i+1]
					}
					if e, ok := frame.errorLine(l, next); ok {
						kept = append(kept, e)
					}
					continue
				}
				if rePytestFileLine.MatchString(l) {
					kept = append(kept, frame.location(l))
					continue
				}
				if rePytestSourceLine.MatchString(l) {
					kept = append(kept, pytestSourceLine(l))
					continue
				}
				continue
			}
			kept = append(kept, l)
			continue
		}

		if inSection == "short test summary info" {
			if rePytestSummaryPassed.MatchString(l) {
				passed++
				continue
			}
			summaryLines = append(summaryLines, l)
			continue
		}

		kept = append(kept, l)
	}
	flushSummary()
	return kept, passed
}
