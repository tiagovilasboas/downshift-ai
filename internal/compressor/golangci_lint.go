// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// GolangciLintLosslessReason is the Reason of a golangci-lint report
// rewritten without loss: every file, position, linter, message, source line
// and caret is kept, and the summary stays as printed. The wrapper prints it
// with no marker and stores nothing (IsLosslessReason).
const GolangciLintLosslessReason = "golangci_lint_lossless_rewrite"

// golangci-lint text output (the default): one row per issue, ending with the
// linter in parentheses, then the source line(s) it points at and a caret
// under the column. v2 closes with a count per linter; v1 has no summary.
//
//	internal/foo/bar.go:12:6: `x` is unused (unused)
//		x := 1
//		^
//	cmd/main.go:8: File is not `gofmt`-ed (gofmt)
//	2 issues:
//	* gofmt: 1
//	* unused: 1
var (
	// "path/file.go:12:6: message (linter)"; the column may be absent.
	reGolangciViolation = lazyre.New(`^(\S+\.go):(\d+):(?:(\d+):)?\s+(.*\S)\s+\(([a-z0-9_-]+)\)\s*$`)
	// Multiline detector: at least one row anywhere carries the "(linter)"
	// suffix. The per-line regex above is anchored for use inside the parser,
	// so detection needs its own (?m) scan.
	reGolangciDetect = lazyre.New(`(?m)^(\S+\.go):(\d+):(?:(\d+):)?\s+.*\([a-z0-9_-]+\)\s*$`)
	// A position row outside the grammar (a typecheck error spread over lines,
	// a go.mod issue): it must not pass for a source line.
	reGolangciPosition = lazyre.New(`^\S+:\d+(?::\d+)?:`)
	reGolangciCaret    = lazyre.New(`^[ \t]*\^$`)
	// "40 issues:" then "* errcheck: 15" per linter.
	reGolangciCount       = lazyre.New(`^\d+ issues?:$`)
	reGolangciLinterCount = lazyre.New(`^\* [a-z0-9_-]+: \d+$`)
)

func isGolangciLint(input []byte) bool {
	return reGolangciDetect.Match(input)
}

// golangciIssue is one issue: its position, linter and message as printed,
// and the source and caret lines under it.
type golangciIssue struct {
	line, col int
	pos       string // "12:6", or "12" with no column
	linter    string
	message   string
	source    []string
	caret     string
}

// row is the issue as the rewrite prints it.
func (i *golangciIssue) row() string {
	return i.pos + " " + i.linter + " " + i.message + "\n"
}

// shown is the source and caret lines with the indentation they share
// dropped, each under a two-space indent: the caret moves left with its line
// and several lines keep their indentation relative to each other.
func (i *golangciIssue) shown() []string {
	lines := i.source
	if i.caret != "" {
		lines = append(append([]string(nil), i.source...), i.caret)
	}
	k := commonIndent(lines)
	out := make([]string, len(lines))
	for n, s := range lines {
		out[n] = "  " + s[k:]
	}
	return out
}

// commonIndent is the length of the leading whitespace every line shares,
// byte for byte.
func commonIndent(lines []string) int {
	if len(lines) == 0 {
		return 0
	}
	first := lines[0]
	k := len(first) - len(strings.TrimLeft(first, " \t"))
	for _, l := range lines[1:] {
		n := 0
		for n < k && n < len(l) && l[n] == first[n] {
			n++
		}
		k = n
	}
	return k
}

type golangciFile struct {
	path   string
	issues []*golangciIssue
}

// golangciReport is a parsed report: its files in first-seen order and its
// summary lines as printed (none for v1).
type golangciReport struct {
	files []*golangciFile
	tail  []string
	total int
}

// parseGolangci reads a golangci-lint text report. A non-empty reason means
// the input is not one (a config error, a typecheck error over several lines,
// a log line).
func parseGolangci(input []byte) (golangciReport, string) {
	var rep golangciReport
	if len(input) == 0 || len(input) > MaxProcessableBytes || input[len(input)-1] != '\n' || !utf8.Valid(input) || strings.ContainsAny(string(input), "\r\x00\x1b") {
		return rep, "golangci_lint_invalid_or_incomplete_input"
	}
	byPath := map[string]*golangciFile{}
	var cur *golangciIssue
	for _, line := range strings.Split(strings.TrimSuffix(string(input), "\n"), "\n") {
		switch {
		case strings.TrimSpace(line) == "":
		case len(rep.tail) > 0:
			if !reGolangciLinterCount.MatchString(line) {
				return rep, "golangci_lint_unrecognized_line"
			}
			rep.tail = append(rep.tail, line)
		case reGolangciCount.MatchString(line):
			rep.tail = append(rep.tail, line)
		case reGolangciViolation.MatchString(line):
			m := reGolangciViolation.FindStringSubmatch(line)
			cur = newGolangciIssue(m)
			f := byPath[m[1]]
			if f == nil {
				f = &golangciFile{path: m[1]}
				byPath[m[1]] = f
				rep.files = append(rep.files, f)
			}
			f.issues = append(f.issues, cur)
			rep.total++
		case cur == nil, cur.caret != "", reGolangciPosition.MatchString(line), strings.HasPrefix(line, "level="):
			return rep, "golangci_lint_unrecognized_line"
		case reGolangciCaret.MatchString(line):
			if len(cur.source) == 0 {
				return rep, "golangci_lint_unrecognized_line"
			}
			cur.caret = line
		default:
			cur.source = append(cur.source, line)
		}
	}
	if rep.total == 0 {
		return rep, "golangci_lint_no_violations_grouped"
	}
	for _, f := range rep.files {
		sort.SliceStable(f.issues, func(a, b int) bool {
			x, y := f.issues[a], f.issues[b]
			return x.line < y.line || (x.line == y.line && x.col < y.col)
		})
	}
	return rep, ""
}

func newGolangciIssue(m []string) *golangciIssue {
	i := &golangciIssue{pos: m[2], linter: m[5], message: m[4]}
	i.line, _ = strconv.Atoi(m[2])
	if m[3] != "" {
		i.pos += ":" + m[3]
		i.col, _ = strconv.Atoi(m[3])
	}
	return i
}

// lossless is the full rewrite: each path once, then its issues in line
// order, each with its source and caret lines. An issue whose source and
// caret repeat the previous issue's at the same line prints them once.
func (rep golangciReport) lossless() string {
	var b strings.Builder
	for _, f := range rep.files {
		b.WriteString(f.path + "\n")
		var prev *golangciIssue
		for _, i := range f.issues {
			b.WriteString(i.row())
			if prev == nil || !sameSource(prev, i) {
				for _, s := range i.shown() {
					b.WriteString(s + "\n")
				}
			}
			prev = i
		}
	}
	if len(rep.tail) > 0 {
		b.WriteString("\n" + strings.Join(rep.tail, "\n") + "\n")
	}
	return b.String()
}

func sameSource(a, b *golangciIssue) bool {
	return a.line == b.line && a.caret == b.caret && strings.Join(a.source, "\n") == strings.Join(b.source, "\n")
}

// compressGolangciLint rewrites a golangci-lint report: the path once per
// file, then one `line:col linter message` row per issue in line order, with
// its source and caret lines under it (indentation dropped). The summary stays
// as printed. Any line outside that grammar keeps the whole report raw. A long
// report has a shorter form once CCR stores the original (StoredDigest).
func compressGolangciLint(input []byte) ([]byte, bool, string) {
	rep, reason := parseGolangci(input)
	if reason != "" {
		return input, false, reason
	}
	out := rep.lossless()
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, GolangciLintLosslessReason
}
