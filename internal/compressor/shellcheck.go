// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatShellcheck is shellcheck's default (tty) report: for each flagged
// line an "In FILE line N:" header, the source line, one caret row per
// finding ("^-- SC2086 (info): Double quote ..."), an optional "Did you
// mean:" fix, and a closing "For more information:" list of wiki links. It
// exits 1 when it reports a finding. It is command-directed.
const FormatShellcheck Format = "shellcheck"

var (
	reShellcheckIn    = lazyre.New(`^In (.+) line (\d+):$`)
	reShellcheckCaret = lazyre.New(`^(\s*)\^-*\^? (SC\d+) \((error|warning|info|style)\): (.+)$`)
	reShellcheckWiki  = lazyre.New(`^  https://www\.shellcheck\.net/wiki/SC\d+ -- `)
)

// shellcheckNote is one distinct finding message, counted.
type shellcheckNote struct {
	key   string
	count int
}

// compressShellcheck prints each flagged line as "FILE:N: SC2086@12 ..."
// (code and column), each fix under it as "  fix: ...", and every distinct
// message once at the end with its count. The echoed source line and the
// wiki links go. Any line it does not know is kept as printed. Output with
// no "In FILE line N:" block stays raw.
func compressShellcheck(input []byte) ([]byte, bool, string) {
	var out strings.Builder
	var notes []shellcheckNote
	index := map[string]int{}
	lines := commandLines(input)
	blocks := 0
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		m := reShellcheckIn.FindStringSubmatch(line)
		switch {
		case m != nil && i+1 < len(lines):
			blocks++
			i++ // the echoed source line
			fmt.Fprintf(&out, "%s:%s:", m[1], m[2])
			for i+1 < len(lines) {
				c := reShellcheckCaret.FindStringSubmatch(lines[i+1])
				if c == nil {
					break
				}
				i++
				fmt.Fprintf(&out, " %s@%d", c[2], len(c[1])+1)
				key := c[2] + " (" + c[3] + "): " + c[4]
				if _, ok := index[key]; !ok {
					index[key] = len(notes)
					notes = append(notes, shellcheckNote{key: key})
				}
				notes[index[key]].count++
			}
			out.WriteString("\n")
		case line == "Did you mean:":
			for i+1 < len(lines) && lines[i+1] != "" {
				i++
				out.WriteString("  fix: " + strings.TrimLeft(lines[i], " \t") + "\n")
			}
		case line == "", line == "For more information:", reShellcheckWiki.MatchString(line):
		default:
			out.WriteString(line + "\n")
		}
	}
	if blocks == 0 {
		return input, false, "no_compression_gain"
	}
	for _, n := range notes {
		fmt.Fprintf(&out, "%s ×%d\n", n.key, n.count)
	}
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "shellcheck_findings_grouped"
}
