// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
)

// The view of a tree listing. tree draws each level with a 4-column prefix
// ("│   ", "├── ", "└── " or the ASCII "|   ", "|-- ", "`-- "); in UTF-8 the
// drawn prefixes cost 6 to 10 bytes a level. The view writes each entry
// indented by two spaces a level, marks a directory with a trailing "/", and
// folds a run of more than treeMaxFiles sibling files to the first
// treeKeepFiles and a count. The root line and the "N directories, M files"
// summary are kept. A run that holds a name with a danger word is not folded.
// Any line it cannot read, or one of tree's own error notes, leaves the output
// whole.
const (
	treeMaxFiles  = 24
	treeKeepFiles = 12
)

var treeUnits = []string{"│   ", "├── ", "└── ", "|   ", "|-- ", "`-- ", "    "}

type treeEntry struct {
	depth int
	name  string
	dir   bool
}

// parseTreeLine reads the depth and name of one entry line.
func parseTreeLine(line string) (treeEntry, bool) {
	depth := 0
	rest := line
	for {
		unit := ""
		for _, u := range treeUnits {
			if strings.HasPrefix(rest, u) {
				unit = u
				break
			}
		}
		if unit == "" {
			break
		}
		depth++
		rest = rest[len(unit):]
		if strings.HasSuffix(unit, "── ") || strings.HasSuffix(unit, "-- ") {
			// The branch unit is the last one before the name.
			if rest == "" {
				return treeEntry{}, false
			}
			return treeEntry{depth: depth, name: rest}, true
		}
	}
	return treeEntry{}, false
}

// compressTree is the tree listing view.
func compressTree(input []byte) ([]byte, bool, string) {
	lines := strings.Split(strings.TrimSuffix(string(input), "\n"), "\n")
	if len(lines) < 2 {
		return input, false, "tree_too_short"
	}
	for _, l := range lines {
		if strings.HasPrefix(l, "tree: ") || strings.Contains(l, "[error opening dir]") || strings.Contains(l, "[recursive, not followed]") {
			return input, false, "tree_error_preserved"
		}
	}
	root := lines[0]
	body := lines[1:]
	var tail []string
	// The report: a blank line, then "N directories, M files".
	if n := len(body); n >= 2 && body[n-2] == "" && strings.Contains(body[n-1], "director") {
		tail = body[n-1:]
		body = body[:n-2]
	}
	entries := make([]treeEntry, 0, len(body))
	for _, l := range body {
		e, ok := parseTreeLine(l)
		if !ok {
			return input, false, "tree_unrecognised_line_preserved"
		}
		entries = append(entries, e)
	}
	for i := range entries {
		entries[i].dir = i+1 < len(entries) && entries[i+1].depth > entries[i].depth
	}
	var b strings.Builder
	b.WriteString(root + "\n")
	for i := 0; i < len(entries); {
		e := entries[i]
		j := i
		for j < len(entries) && entries[j].depth == e.depth && !entries[j].dir {
			j++
		}
		if j-i > treeMaxFiles && !treeRunHasDanger(entries[i:j]) {
			for _, f := range entries[i : i+treeKeepFiles] {
				writeTreeEntry(&b, f)
			}
			fmt.Fprintf(&b, "%s[... %d more files]\n", strings.Repeat("  ", e.depth-1), j-i-treeKeepFiles)
			i = j
			continue
		}
		writeTreeEntry(&b, e)
		i++
	}
	if len(tail) > 0 {
		b.WriteString(tail[0] + "\n")
	}
	if b.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(b.String()), true, "tree drawn with indentation"
}

// treeRunHasDanger is true when a name in the run holds a danger word: the
// run is kept whole so that name stays in view.
func treeRunHasDanger(run []treeEntry) bool {
	for _, e := range run {
		if reDangerWord.MatchString(e.name) {
			return true
		}
	}
	return false
}

func writeTreeEntry(b *strings.Builder, e treeEntry) {
	b.WriteString(strings.Repeat("  ", e.depth-1) + e.name)
	if e.dir && !strings.HasSuffix(e.name, "/") {
		b.WriteString("/")
	}
	b.WriteString("\n")
}
