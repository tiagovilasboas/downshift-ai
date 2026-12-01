// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"fmt"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Karma, as `ng test --watch=false` prints it on stdout.
var (
	// "Chrome Headless 158.0.0.0 (Mac OS 10.15.7): Executed 3 of 3 SUCCESS (0.056 secs / 0.046 secs)"
	reKarmaProgress = lazyre.New(`^(.+): Executed (\d+) of (\d+)( \(skipped \d+\))? SUCCESS \(([^()]*)\)$`)
	// "01 12 2026 09:46:22.701:INFO [karma-server]: Karma v6.4.4 server started at ..."
	reKarmaInfo = lazyre.New(`^\d\d \d\d \d{4} \d\d:\d\d:\d\d\.\d{3}:INFO \[[^\]]+\]: `)
	// "TOTAL: 3 SUCCESS"
	reKarmaTotal = lazyre.New(`(?m)^TOTAL: (\d+) SUCCESS$`)
	// Any failed or errored spec, or a failed total, keeps the run raw.
	reKarmaFailure = lazyre.New(`(?m)(?: FAILED$|\(\d+ FAILED\)|^TOTAL: \d+ FAILED|:(?:ERROR|WARN) \[| ERROR$)`)
)

// karmaRewrite is the only cursor movement Karma's progress reporter emits:
// move up one line and erase it, then print the new progress line.
var karmaRewrite = []byte("\x1b[1A\x1b[2K")

// renderKarmaProgress returns the text a terminal shows for Karma output that
// rewrites its progress line. Only the exact rewrite of one progress line by
// another is rendered; any other escape (colour aside), or a rewrite that
// replaces anything but a progress line or prints anything but one, reports
// false and the bytes stay raw.
func renderKarmaProgress(input []byte) ([]byte, bool) {
	if !bytes.Contains(input, karmaRewrite) {
		return nil, false
	}
	lines := bytes.Split(input, []byte("\n"))
	out := make([][]byte, 0, len(lines))
	for _, line := range lines {
		if rest, ok := bytes.CutPrefix(line, karmaRewrite); ok {
			if len(out) == 0 || !reKarmaProgress.Match(out[len(out)-1]) || !reKarmaProgress.Match(rest) {
				return nil, false
			}
			out[len(out)-1] = rest
			continue
		}
		if bytes.IndexByte(line, 0x1b) != -1 {
			plain, ok := stripColour(line)
			if !ok {
				return nil, false
			}
			line = plain
		}
		out = append(out, line)
	}
	return bytes.Join(out, []byte("\n")), true
}

// isKarma returns true if input carries a Karma total line.
func isKarma(input []byte) bool {
	return bytes.Contains(input, []byte("TOTAL: ")) && bytes.Contains(input, []byte(": Executed "))
}

// compressKarma folds a green Karma run, already rendered, to its final
// progress line. Every line must be a Karma INFO line, the one progress line
// or the total; a WARN, an ERROR, a console LOG or a failed spec keeps the
// run raw.
func compressKarma(input []byte) ([]byte, bool, string) {
	if reKarmaFailure.Match(input) {
		return input, false, "karma_failure_preserved"
	}
	var progress [][]byte
	total := ""
	for _, line := range bytes.Split(input, []byte("\n")) {
		switch {
		case len(bytes.TrimSpace(line)) == 0, reKarmaInfo.Match(line):
		case reKarmaProgress.Match(line):
			if progress != nil {
				return input, false, "karma_several_progress_lines_preserved"
			}
			progress = reKarmaProgress.FindSubmatch(line)
		case reKarmaTotal.Match(line):
			if total != "" {
				return input, false, "karma_several_totals_preserved"
			}
			total = string(reKarmaTotal.FindSubmatch(line)[1])
		default:
			return input, false, "karma_unrecognised_line_preserved"
		}
	}
	if progress == nil || total == "" || string(progress[2]) != total {
		return input, false, "karma_incomplete_run_preserved"
	}
	out := fmt.Sprintf("PASS karma: %s of %s SUCCESS%s on %s (%s)\n",
		progress[2], progress[3], progress[4], progress[1], progress[5])
	return []byte(out), true, "karma_compacted"
}
