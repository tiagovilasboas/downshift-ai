// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// decodeGrepContext expands GroupGrepContext output back to grep's own form,
// by the rule its doc comment states. Test-only.
func decodeGrepContext(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	header := ""
	for i, l := range lines {
		if !strings.HasPrefix(l, grepContextIndent) {
			header = ""
			if strings.HasSuffix(l, ":") && i+1 < len(lines) && strings.HasPrefix(lines[i+1], grepContextIndent) {
				header = strings.TrimSuffix(l, ":")
				continue
			}
			out = append(out, l)
			continue
		}
		row := strings.TrimPrefix(l, grepContextIndent)
		if row == grepContextSep {
			out = append(out, row)
			continue
		}
		n := 0
		for n < len(row) && row[n] >= '0' && row[n] <= '9' {
			n++
		}
		out = append(out, header+string(row[n])+row)
	}
	return strings.Join(out, "\n")
}
