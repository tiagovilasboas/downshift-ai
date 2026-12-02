// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
)

// golangciStoredDigest is the golangci-lint form of StoredDigest: false
// unless the input is a report whose lossless rewrite passes
// StoredDigestBudget; the digest then prints LintDigestBudget.
func golangciStoredDigest(input []byte, cwd string) ([]byte, bool) {
	rep, reason := parseGolangci(input)
	if reason != "" {
		return nil, false
	}
	prefixes := cwdPrefixes(cwd)
	for _, f := range rep.files {
		f.path = digestPath(f.path, prefixes)
	}
	if len(rep.lossless()) <= StoredDigestBudget {
		return nil, false
	}
	return []byte(rep.digest(LintDigestBudget)), true
}

// digest prints the summary as printed (v2 counts every linter; a v1 report
// has none, so the issue count and top linters stand in), the top files, then
// the first issue rows per file while they fit budget (at least one), and how
// many issues and files it left out. Every row shown keeps its line:col,
// linter and message; source and caret lines are left to the file itself.
func (rep golangciReport) digest(budget int) string {
	var head strings.Builder
	linters, files := map[string]int{}, map[string]int{}
	var linterOrder, fileOrder []string
	for _, f := range rep.files {
		fileOrder = append(fileOrder, f.path)
		files[f.path] = len(f.issues)
		for _, i := range f.issues {
			if linters[i.linter] == 0 {
				linterOrder = append(linterOrder, i.linter)
			}
			linters[i.linter]++
		}
	}
	if len(rep.tail) > 0 {
		head.WriteString(strings.Join(rep.tail, "\n") + "\n")
	} else {
		head.WriteString(fmt.Sprintf("%d issues\ntop linters: %s\n", rep.total, topCounts(linterOrder, linters)))
	}
	head.WriteString("top files: " + topCounts(fileOrder, files) + "\n")
	var body strings.Builder
	shown, room := 0, budget-head.Len()
	full := false
	for _, f := range rep.files {
		for n, i := range f.issues {
			add := i.row()
			if n == 0 {
				add = f.path + "\n" + add
			}
			if shown > 0 && body.Len()+len(add) > room {
				full = true
				break
			}
			body.WriteString(add)
			shown++
		}
		if full {
			break
		}
	}
	if left := rep.total - shown; left > 0 {
		leftFiles, seen := 0, 0
		for _, f := range rep.files {
			if seen+len(f.issues) > shown {
				leftFiles++
			}
			seen += len(f.issues)
		}
		body.WriteString(fmt.Sprintf("… %d more issues in %d files\n", left, leftFiles))
	}
	return head.String() + body.String()
}
