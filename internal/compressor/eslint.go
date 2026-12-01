// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// reEslintSummary matches ESLint's stylish summary line,
// "✖ 3 problems (2 errors, 1 warning)"; it names the format (detect.go).
// The stylish rewrite lives in eslint_stylish.go.
var reEslintSummary = lazyre.New(`(?m)^[✖✗x]?\s*(\d+)\s+problems?\s+\((\d+)\s+errors?,\s*(\d+)\s+warnings?\)`)

func isEslint(input []byte) bool {
	return reEslintSummary.Match(input)
}

// violationGroups accumulates linter violations grouped by file in a stable,
// deterministic order. Shared by all linter compressors.
type violationGroups struct {
	order  []string
	byFile map[string]*fileViolations
}

type fileViolations struct {
	errors   int
	warnings int
	rules    []string
	seenRule map[string]bool
}

func newViolationGroups() *violationGroups {
	return &violationGroups{byFile: make(map[string]*fileViolations)}
}

func (g *violationGroups) ensure(file string) *fileViolations {
	fv, ok := g.byFile[file]
	if !ok {
		fv = &fileViolations{seenRule: make(map[string]bool)}
		g.byFile[file] = fv
		g.order = append(g.order, file)
	}
	return fv
}

func (g *violationGroups) add(file string, isError bool, rule string) {
	fv := g.ensure(file)
	if isError {
		fv.errors++
	} else {
		fv.warnings++
	}
	if rule != "" && !fv.seenRule[rule] {
		fv.seenRule[rule] = true
		fv.rules = append(fv.rules, rule)
	}
}

func (g *violationGroups) fileCount() int {
	n := 0
	for _, f := range g.order {
		fv := g.byFile[f]
		if fv.errors > 0 || fv.warnings > 0 {
			n++
		}
	}
	return n
}

// render produces one compact line per file:
//
//	file.ts: 2 errors, 1 warning (no-console, eqeqeq)
//
// followed by a total line. Files with no violations are skipped.
func (g *violationGroups) render(tool string) []byte {
	var buf strings.Builder
	totalErr, totalWarn := 0, 0
	for _, file := range g.order {
		fv := g.byFile[file]
		if fv.errors == 0 && fv.warnings == 0 {
			continue
		}
		totalErr += fv.errors
		totalWarn += fv.warnings
		buf.WriteString(file)
		buf.WriteString(": ")
		buf.WriteString(pluralCount(fv.errors, "error", "errors"))
		if fv.warnings > 0 {
			buf.WriteString(", ")
			buf.WriteString(pluralCount(fv.warnings, "warning", "warnings"))
		}
		if len(fv.rules) > 0 {
			rules := append([]string(nil), fv.rules...)
			sort.Strings(rules)
			buf.WriteString(" (")
			buf.WriteString(strings.Join(rules, ", "))
			buf.WriteString(")")
		}
		buf.WriteString("\n")
	}
	fmt.Fprintf(&buf, "%s: %d errors, %d warnings across %d files\n", tool, totalErr, totalWarn, g.fileCount())
	return []byte(buf.String())
}

func pluralCount(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}
