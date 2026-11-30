// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// node --test prints TAP version 13 when stdout is not a terminal. A passing
// subtest is `ok N - name`, a `# Subtest: name` comment before it and a YAML
// block (`---` ... `...`) after it that holds only a duration. The compactor
// drops those three parts of each passing result and keeps every other line
// byte for byte: each `not ok` line with its whole YAML block (error,
// expected, actual, location, stack), console output a test printed, and the
// `# tests` ... `# duration_ms` summary. One line leads with the counts.
// A transcript with no `# pass` / `# fail` summary stays raw.

var (
	reNodeTapVersion = lazyre.New(`^TAP version 1\d$`)
	reNodeTapSuites  = lazyre.New(`(?m)^# suites \d+$`)
	reNodeTapPass    = lazyre.New(`(?m)^# pass \d+$`)
	reNodeTapNotOK   = lazyre.New(`^(\s*)not ok \d+`)
	reNodeTapFailure = lazyre.New(`(?m)^\s*not ok \d+|^# fail [1-9]`)
	reNodeTapOK      = lazyre.New(`^(\s*)ok \d+`)
	reNodeTapSub     = lazyre.New(`^\s*# Subtest: `)
	reNodeTapPlan    = lazyre.New(`^\s+1\.\.\d+$`)
	reNodeTapCount   = lazyre.New(`^# (tests|suites|pass|fail|cancelled|skipped|todo) (\d+)$`)
	reNodeTapQuiet   = lazyre.New(`^\s*(?:duration_ms|type): `)
)

// isNodeTap reports whether input is the TAP report of node --test: the
// version line (after an npm banner at most), then the `# suites` and `# pass`
// summary lines node adds.
func isNodeTap(input []byte) bool {
	return nodeTapStart(strings.Split(string(input), "\n")) >= 0 &&
		reNodeTapSuites.Match(input) && reNodeTapPass.Match(input)
}

// IsNodeTap is isNodeTap for a caller outside the package.
func IsNodeTap(input []byte) bool { return isNodeTap(input) }

// nodeTapStart is the index of the TAP version line, or -1. Only npm's
// "> ..." banner lines and blank lines may come before it.
func nodeTapStart(lines []string) int {
	for i, line := range lines {
		switch {
		case reNodeTapVersion.MatchString(line):
			return i
		case line == "" || strings.HasPrefix(line, "> "):
		default:
			return -1
		}
	}
	return -1
}

// compressNodeTest compacts a node --test report that exited zero.
func compressNodeTest(input []byte) ([]byte, bool, string) {
	out, reason := compactNodeTap(string(input))
	if reason != "" {
		return nil, false, reason
	}
	return []byte(out), true, "node test TAP report folded"
}

// compactNodeTap is the shared core, for a clean and for a failed run.
func compactNodeTap(text string) (string, string) {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	start := nodeTapStart(lines)
	if start < 0 {
		return "", "node_test_not_tap"
	}
	counts := map[string]string{}
	var body []string
	for i := start + 1; i < len(lines); {
		line := lines[i]
		if m := reNodeTapOK.FindStringSubmatch(line); m != nil {
			i = skipPassedTap(lines, i, m[1], &body)
			continue
		}
		if m := reNodeTapNotOK.FindStringSubmatch(line); m != nil {
			// The failure line and every line of its block, as written.
			body = append(body, line)
			i++
			for ; i < len(lines) && strings.HasPrefix(lines[i], m[1]+"  "); i++ {
				body = append(body, lines[i])
			}
			continue
		}
		if reNodeTapSub.MatchString(line) || reNodeTapPlan.MatchString(line) {
			i++
			continue
		}
		if c := reNodeTapCount.FindStringSubmatch(line); c != nil {
			counts[c[1]] = c[2]
		}
		body = append(body, line)
		i++
	}
	if counts["pass"] == "" || counts["fail"] == "" {
		return "", "node_test_no_summary"
	}
	head := fmt.Sprintf("node --test: %s passed, %s failed", counts["pass"], counts["fail"])
	for _, k := range []string{"cancelled", "skipped", "todo"} {
		if counts[k] != "" && counts[k] != "0" {
			head += ", " + counts[k] + " " + k
		}
	}
	var out strings.Builder
	for _, l := range lines[:start] {
		out.WriteString(l + "\n")
	}
	out.WriteString(head + "\n")
	for _, l := range body {
		out.WriteString(l + "\n")
	}
	return out.String(), ""
}

// skipPassedTap drops the passing result at lines[i] and its YAML block when
// the block holds only duration and type keys; any other block is kept as
// written. It returns the index of the next line.
func skipPassedTap(lines []string, i int, indent string, body *[]string) int {
	next := i + 1
	if next >= len(lines) || lines[next] != indent+"  ---" {
		return next
	}
	end := -1
	for j := next + 1; j < len(lines); j++ {
		if lines[j] == indent+"  ..." {
			end = j
			break
		}
		if !reNodeTapQuiet.MatchString(lines[j]) {
			break
		}
	}
	if end < 0 {
		*body = append(*body, lines[i])
		return next
	}
	return end + 1
}
