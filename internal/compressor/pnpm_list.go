// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatPnpmList is the tree `pnpm list` (`pnpm ls`) prints.
const FormatPnpmList Format = "pnpm_list"

// A `pnpm list --depth 1` run prints a legend, a project header, a section
// per dependency kind and, under each direct dependency, its own tree:
//
//	Legend: production dependency, optional only, dev only
//
//	site@0.1.0 /path/to/site (PRIVATE)
//
//	dependencies:
//	next 15.5.28
//	├── @next/env 15.5.28
//	└── react 19.3.0 peer
var (
	rePnpmLegend  = lazyre.New(`^Legend: production dependency, optional only, dev only$`)
	rePnpmProject = lazyre.New(`^\S+@\S+ \S.*$`)
	rePnpmSection = lazyre.New(`^(?:dependencies|devDependencies|optionalDependencies|peerDependencies):$`)
	rePnpmDirect  = lazyre.New(`^(?:@[^/\s]+/)?[^@\s]+ \S+(?: [a-z]+)?$`)
	rePnpmDetect  = lazyre.New(`(?m)^Legend: production dependency, optional only, dev only$`)
)

func isPnpmList(input []byte) bool {
	return rePnpmDetect.Match(input)
}

// pnpmChild is a line of a dependency's own tree.
func pnpmChild(line string) bool {
	for _, p := range []string{"├── ", "└── ", "│   ", "    "} {
		if strings.HasPrefix(line, p) {
			return true
		}
	}
	return false
}

// compressPnpmList keeps the project header, the section names and every
// direct dependency with its version, and replaces each dependency's own tree
// by the count of its direct children, as " (+N)". The legend and blank lines
// go; any other line (a WARN, an error) keeps the output raw.
func compressPnpmList(input []byte) ([]byte, bool, string) {
	var out []string
	children, direct := 0, -1
	flush := func() {
		if direct >= 0 && children > 0 {
			out[direct] += fmt.Sprintf(" (+%d)", children)
		}
		children, direct = 0, -1
	}
	for _, line := range strings.Split(strings.TrimSuffix(string(input), "\n"), "\n") {
		switch {
		case line == "", rePnpmLegend.MatchString(line):
		case pnpmChild(line):
			if direct < 0 {
				return input, false, "pnpm_list_unrecognized_preserved"
			}
			if strings.HasPrefix(line, "├── ") || strings.HasPrefix(line, "└── ") {
				children++
			}
		case rePnpmSection.MatchString(line):
			flush()
			out = append(out, line)
		case rePnpmDirect.MatchString(line):
			flush()
			out = append(out, line)
			direct = len(out) - 1
		case rePnpmProject.MatchString(line):
			flush()
			out = append(out, line)
		default:
			return input, false, "pnpm_list_unrecognized_preserved"
		}
	}
	flush()
	res := strings.Join(out, "\n") + "\n"
	if len(res) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(res), true, "pnpm_list_trees_counted"
}
