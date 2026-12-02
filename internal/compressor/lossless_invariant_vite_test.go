// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"fmt"
	"regexp"
	"strings"
)

var reViteInvRow = regexp.MustCompile(`^(\S+)\s+\d+(?:\.\d+)? (?:B|kB|MB)(?: │ .*)?$`)

// viteBuildInvariant: the header counts every row of the asset table; each
// row comes back by name or is counted in the "+N more files" line; every
// line outside the table, progress lines and banner aside, comes back
// verbatim (vite_build).
func viteBuildInvariant(in, out []byte) []string {
	got := string(out)
	var problems []string
	rows, named := 0, 0
	for _, l := range strings.Split(strings.TrimSuffix(string(in), "\n"), "\n") {
		switch {
		case l == "", strings.HasPrefix(l, "> "), strings.HasPrefix(l, "vite v"), strings.HasPrefix(l, "✓ "),
			l == "transforming...", l == "rendering chunks...", l == "computing gzip size...":
		case reViteInvRow.MatchString(l):
			rows++
			if strings.Contains(got, "\n"+reViteInvRow.FindStringSubmatch(l)[1]+" ") {
				named++
			}
		default:
			if !strings.Contains(got, l+"\n") {
				problems = append(problems, "line lost: "+l)
			}
		}
	}
	if !strings.Contains(got, fmt.Sprintf(", %d files, ", rows)) {
		problems = append(problems, fmt.Sprintf("header does not count %d files", rows))
	}
	if folded := rows - named; folded > 0 && !strings.Contains(got, fmt.Sprintf("\n+%d more files, ", folded)) {
		problems = append(problems, fmt.Sprintf("%d rows neither named nor counted", folded))
	}
	return problems
}
