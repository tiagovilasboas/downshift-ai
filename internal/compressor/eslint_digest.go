// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"sort"
	"strings"
)

// StoredDigestBudget is the most a stored digest prints before its marker,
// and the size a lossless rewrite must pass before it is replaced by one.
// 2 KiB is about 500 tokens: room for the counts, the top rules and files and
// some 30 problems with their positions and messages, a working set an agent
// fixes before it runs the linter again. A rewrite under it (some 30
// problems) prints whole: cutting it would save less than the retrieve an
// agent may then need. On a 171-problem run 3 KiB printed 3,150 bytes for 50
// problems and 2 KiB 2,118 for 32, so savings win (CCR keeps the original).
const StoredDigestBudget = 2 << 10

// LintDigestBudget is the most an eslint or golangci-lint stored digest
// prints: the counts and about five rows. CCR keeps the full report and the
// marker retrieves it, so savings win: on a 40-issue
// golangci-lint run 2 KiB printed 2,079 bytes, this prints about a quarter.
const LintDigestBudget = 576

// StoredDigest is the shorter form of a format's output that may be printed
// only once CCR stored the raw output: the caller appends the retrieve marker.
// It reports false when the format has none, the input is not that format, or
// the full rewrite already fits StoredDigestBudget. A path under cwd loses
// that prefix as StripNoise would drop it ("" strips nothing).
func StoredDigest(input []byte, f Format, cwd string) ([]byte, bool) {
	switch f {
	case FormatEslint:
		return eslintStoredDigest(input, cwd)
	case FormatGolangciLint:
		return golangciStoredDigest(input, cwd)
	case FormatCargoBuild, FormatCargoClippy:
		return cargoFailedDigest(input)
	case FormatGitLog:
		return gitLogOnelineDigest(input)
	case FormatGitBranch:
		return gitBranchListDigest(input)
	case FormatPytest:
		return pytestFailedDigest(input)
	case FormatDockerPs:
		return dockerPsDigest(input)
	case FormatKubectlPods:
		return kubectlPodsDigest(input)
	case FormatGitDiff:
		return gitStatStoredDigest(input)
	case FormatGitShow:
		return gitShowStoredDigest(input)
	case FormatGrep:
		return grepStoredDigest(input)
	}
	return nil, false
}

func eslintStoredDigest(input []byte, cwd string) ([]byte, bool) {
	rep, reason := parseEslint(input)
	if reason != "" {
		return nil, false
	}
	prefixes := cwdPrefixes(cwd)
	for _, file := range rep.files {
		file.path = digestPath(file.path, prefixes)
	}
	if len(rep.lossless()) <= StoredDigestBudget {
		return nil, false
	}
	return []byte(rep.digest(LintDigestBudget)), true
}

// digestPath drops a cwd prefix from a report's file path, as StripNoise
// would; a path with a danger word stays as printed.
func digestPath(path string, prefixes []string) string {
	if keepLineRaw(path) {
		return path
	}
	for _, p := range prefixes {
		path = trimPrefixAtBoundaries(path, p)
	}
	return path
}

// eslintTopN is how many rules and files the digest ranks.
const eslintTopN = 5

// digest prints the summary and fixable lines, the top rules and files by
// problem count, then the first problems in the lossless per-file form while
// they fit budget (at least one), and how many problems and files it left
// out. Every problem shown keeps its line:col and message.
func (rep eslintReport) digest(budget int) string {
	var head strings.Builder
	head.WriteString(strings.Join(rep.tail, "\n") + "\n")
	rules, files := map[string]int{}, map[string]int{}
	var ruleOrder, fileOrder []string
	total := 0
	for _, f := range rep.files {
		for _, p := range f.problems {
			n := len(p.positions)
			total += n
			if files[f.path] == 0 {
				fileOrder = append(fileOrder, f.path)
			}
			files[f.path] += n
			if p.rule != "" {
				if rules[p.rule] == 0 {
					ruleOrder = append(ruleOrder, p.rule)
				}
				rules[p.rule] += n
			}
		}
	}
	if len(ruleOrder) > 0 {
		head.WriteString("top rules: " + topCounts(ruleOrder, rules) + "\n")
	}
	head.WriteString("top files: " + topCounts(fileOrder, files) + "\n")
	var body strings.Builder
	shown, room := 0, budget-head.Len()
	full := false
	for _, f := range rep.files {
		for i, p := range f.problems {
			add := p.row()
			if i == 0 {
				add = f.path + "\n" + add
			}
			if shown > 0 && body.Len()+len(add) > room {
				full = true
				break
			}
			body.WriteString(add)
			shown += len(p.positions)
		}
		if full {
			break
		}
	}
	left, leftFiles := total-shown, 0
	if left > 0 {
		seen := 0
		for _, f := range rep.files {
			n := 0
			for _, p := range f.problems {
				n += len(p.positions)
			}
			if seen+n > shown {
				leftFiles++
			}
			seen += n
		}
		body.WriteString(fmt.Sprintf("… %d more problems in %d files\n", left, leftFiles))
	}
	return head.String() + body.String()
}

// topCounts ranks names by count (ties keep first-seen order) and prints the
// first eslintTopN as `name ×N`.
func topCounts(order []string, counts map[string]int) string {
	ranked := append([]string(nil), order...)
	sort.SliceStable(ranked, func(i, j int) bool { return counts[ranked[i]] > counts[ranked[j]] })
	if len(ranked) > eslintTopN {
		ranked = ranked[:eslintTopN]
	}
	parts := make([]string, len(ranked))
	for i, n := range ranked {
		parts[i] = fmt.Sprintf("%s ×%d", n, counts[n])
	}
	return strings.Join(parts, ", ")
}
