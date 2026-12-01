// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatECS is Easy Coding Standard (`ecs check`, symplify/easy-coding-standard).
const FormatECS Format = "ecs"

// A clean `ecs check` prints a Symfony progress bar per step and one verdict:
//
//	0/2 [░░░░░░░░░░░░░░░░░░░░░░░░░░░░]   0%
//	2/2 [▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓] 100%
//
//	[OK] No errors found. Great job - your code is shiny in style!
//
// A run with findings prints each file's diff and an [ERROR] or [WARNING]
// verdict; that is the answer, so it stays raw.
var (
	reECSClean    = lazyre.New(`^ \[OK\] No errors found\. Great job - your code is shiny in style!\s*$`)
	reECSProgress = lazyre.New(`^\s*(\d+)/(\d+) \[[░▓]*\]\s+\d+%$`)
	// reECSDetect names a line only ECS prints, clean or not.
	reECSDetect = lazyre.New(`(?m)^ \[OK\] No errors found\. Great job - your code is shiny in style!|^ \[(?:ERROR|WARNING)\] \d+ errors? (?:is|are) fixable! Just add "--fix"`)
)

func isECS(input []byte) bool {
	return reECSDetect.Match(input)
}

// compressECS replaces a clean run with its verdict and the file count. Any
// line other than the progress bar and the clean verdict keeps the run raw.
func compressECS(input []byte) ([]byte, bool, string) {
	clean := false
	files := ""
	for _, line := range strings.Split(string(input), "\n") {
		switch {
		case strings.TrimSpace(line) == "":
		case reECSClean.MatchString(line):
			clean = true
		case reECSProgress.MatchString(line):
			files = reECSProgress.FindStringSubmatch(line)[2]
		default:
			return input, false, "ecs_findings_preserved"
		}
	}
	if !clean {
		return input, false, "ecs_no_verdict_preserved"
	}
	out := "✓ ecs: no errors\n"
	switch files {
	case "":
	case "1":
		out = "✓ ecs: no errors in 1 file\n"
	default:
		out = fmt.Sprintf("✓ ecs: no errors in %s files\n", files)
	}
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, "ecs_clean"
}
