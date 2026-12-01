// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// EslintLosslessReason is the Reason of an ESLint stylish report rewritten
// without loss: every file, position, severity, rule and message is kept, and
// the summary and fixable lines stay as printed. The wrapper prints it with
// no marker and stores nothing (IsLosslessReason).
const EslintLosslessReason = "eslint_lossless_rewrite"

// ESLint "stylish" formatter output (the default), padded into columns:
//
//	/abs/path/to/file.ts
//	  12:5   error    Unexpected console statement  no-console
//	  18:1   warning  Missing return type           @typescript-eslint/explicit-...
//
//	✖ 3 problems (2 errors, 1 warning)
//	  1 error and 0 warnings potentially fixable with the `--fix` option.
var (
	// A file header: an absolute or relative path (POSIX, drive or UNC).
	reEslintFile = lazyre.New(`^(?:[./~]|\\\\|[A-Za-z]:[\\/])\S.*$`)
	// "  12:5  error  message  rule-name"; the rule column may be empty (a
	// parsing error has no rule).
	reEslintProblem = lazyre.New(`^\s+(\d+:\d+)\s+(error|warning)\s+(\S.*?)\s*$`)
	// The message and the rule are split by the last run of two spaces.
	reEslintRule = lazyre.New(`^(.*\S)\s{2,}([@A-Za-z0-9][@A-Za-z0-9/_.-]*)$`)
	// "  57 errors and 0 warnings potentially fixable with the `--fix` option."
	reEslintFixable = lazyre.New("^\\s+\\d+ errors? and \\d+ warnings? potentially fixable with the `--fix` option\\.$")
)

// eslintProblem is one row: its severity, rule and message, and every
// position at which the file reported that same row.
type eslintProblem struct {
	key       string // severity, rule and message as printed after the positions
	rule      string // "" for a problem with no rule (a parsing error)
	positions []string
}

// row is the problem as the rewrite prints it.
func (p *eslintProblem) row() string {
	return strings.Join(p.positions, ",") + " " + p.key + "\n"
}

type eslintFile struct {
	path     string
	problems []*eslintProblem
	byKey    map[string]*eslintProblem
}

func (f *eslintFile) add(pos, key, rule string) {
	if p, ok := f.byKey[key]; ok {
		p.positions = append(p.positions, pos)
		return
	}
	p := &eslintProblem{key: key, rule: rule, positions: []string{pos}}
	f.byKey[key] = p
	f.problems = append(f.problems, p)
}

// eslintReport is a parsed stylish report: its files in order and its
// summary and fixable lines as printed.
type eslintReport struct {
	files []*eslintFile
	tail  []string
}

// parseEslint reads a stylish report. A non-empty reason means the input is
// not one (a stack trace, a config error, the --max-warnings notice).
func parseEslint(input []byte) (eslintReport, string) {
	var rep eslintReport
	if len(input) == 0 || len(input) > MaxProcessableBytes || input[len(input)-1] != '\n' || !utf8.Valid(input) || strings.ContainsAny(string(input), "\r\x00\x1b") {
		return rep, "eslint_invalid_or_incomplete_input"
	}
	if !reEslintSummary.Match(input) {
		return rep, "eslint_no_summary"
	}
	var cur *eslintFile
	for _, line := range strings.Split(strings.TrimSuffix(string(input), "\n"), "\n") {
		switch {
		case strings.TrimSpace(line) == "":
			cur = nil
		case len(rep.tail) > 0 || reEslintSummary.MatchString(line):
			if len(rep.tail) > 0 && !reEslintFixable.MatchString(line) {
				return rep, "eslint_unrecognized_line"
			}
			rep.tail = append(rep.tail, strings.TrimRight(line, " "))
		case reEslintProblem.MatchString(line):
			if cur == nil {
				return rep, "eslint_violation_without_file"
			}
			m := reEslintProblem.FindStringSubmatch(line)
			key, rule := m[2]+" "+m[3], ""
			if r := reEslintRule.FindStringSubmatch(m[3]); r != nil {
				key, rule = m[2]+" "+r[2]+" "+r[1], r[2]
			}
			cur.add(m[1], key, rule)
		case reEslintFile.MatchString(line):
			cur = &eslintFile{path: strings.TrimRight(line, " "), byKey: map[string]*eslintProblem{}}
			rep.files = append(rep.files, cur)
		default:
			return rep, "eslint_unrecognized_line"
		}
	}
	if len(rep.files) == 0 || len(rep.tail) == 0 {
		return rep, "eslint_no_violations_grouped"
	}
	return rep, ""
}

// lossless is the full rewrite: every file and every problem row.
func (rep eslintReport) lossless() string {
	var b strings.Builder
	for _, f := range rep.files {
		b.WriteString(f.path + "\n")
		for _, p := range f.problems {
			b.WriteString(p.row())
		}
	}
	b.WriteString("\n" + strings.Join(rep.tail, "\n") + "\n")
	return b.String()
}

// compressEslint rewrites an ESLint stylish report: the path once per file,
// then one `line:col severity rule message` row per problem with the column
// padding gone. Rows of one file with the same severity, rule and message
// share a line that lists every position (`1:9,4:12 error semi Missing
// semicolon`), so nothing is lost. The summary and fixable lines stay as
// printed. Any line outside that grammar (a stack trace, a config error, the
// --max-warnings notice) keeps the whole report raw. A long report has a
// shorter form once CCR stores the original (EslintDigest).
func compressEslint(input []byte) ([]byte, bool, string) {
	rep, reason := parseEslint(input)
	if reason != "" {
		return input, false, reason
	}
	out := rep.lossless()
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, EslintLosslessReason
}
