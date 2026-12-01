// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Minitest output, as `rake test` and `rails test` print it.
var (
	// "10 runs, 20 assertions, 0 failures, 0 errors, 0 skips"
	reMinitestSummary = lazyre.New(`(?m)^(\d+) runs, (\d+) assertions, (\d+) failures, (\d+) errors, (\d+) skips\r?$`)
	// "Finished in 0.012345s, 810.0000 runs/s, 1620.0000 assertions/s."
	reMinitestFinished = lazyre.New(`(?m)^Finished in (\d+(?:\.\d+)?)s, `)
	// A failure, an error or a backtrace anywhere keeps the run raw.
	reMinitestFailure = lazyre.New(`(?m)(?:^\s*\d+\) (?:Failure|Error):|^\s*[1-9]\d* failures|, [1-9]\d* (?:failures|errors),)`)
)

// reMinitestKnownLine matches every line of a green run: the seed, the
// "# Running:" header, Rails' parallel banner, the progress dots (S is a
// skip, counted in the summary), the skip notice, the timing and the summary.
var reMinitestKnownLine = lazyre.New(`^(Run options: .*|# Running:|Running \d+ tests in .*|[.S]+|You have skipped tests\. Run with --verbose for details\.|Finished in \d+(?:\.\d+)?s, .*|\d+ runs, \d+ assertions, 0 failures, 0 errors, \d+ skips)$`)

// isMinitest returns true if input carries a Minitest summary line.
func isMinitest(input []byte) bool {
	return reMinitestSummary.Match(input)
}

// minitestLinesRecognised reports whether every non-blank line is a line of a
// green run. Anything else (a warning, a puts, a failure) keeps the run raw.
func minitestLinesRecognised(input []byte) bool {
	for _, line := range bytes.Split(input, []byte("\n")) {
		line = bytes.TrimRight(line, "\r")
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		if !reMinitestKnownLine.Match(line) {
			return false
		}
	}
	return true
}

// compressMinitest folds a green Minitest run to its summary. A failure, an
// error or any line outside a green run's shape is preserved in full.
func compressMinitest(input []byte) ([]byte, bool, string) {
	if reMinitestFailure.Match(input) {
		return input, false, "minitest_failure_preserved"
	}
	if !minitestLinesRecognised(input) {
		return input, false, "minitest_unrecognised_line_preserved"
	}
	all := reMinitestSummary.FindAllSubmatch(input, -1)
	if len(all) != 1 {
		return input, false, "minitest_no_single_summary"
	}
	m := all[0]
	duration := "?"
	if f := reMinitestFinished.FindSubmatch(input); f != nil {
		duration = string(f[1]) + "s"
	}
	out := fmt.Sprintf("PASS minitest: %s runs, %s assertions, 0 failures, 0 errors, %s skips (%s)\n", m[1], m[2], m[5], duration)
	return []byte(out), true, "minitest_compacted"
}
