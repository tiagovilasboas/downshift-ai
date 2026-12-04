// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"path"
	"strconv"
	"strings"
)

// Stored digest of a bare `git diff --stat`. A directory holding at least
// gitStatDigestGroup files prints as one row, "dir/ (13 files, ~469 changes)";
// every other file keeps its own "path | N" row. A path is a file name, not a
// failure line, so a danger word in it (errors.go) does not keep it out of its
// group. The summary line stays. It prints only once CCR stored
// the raw stat, which returns the per-file counts.
const gitStatDigestGroup = 3

type gitStatRow struct {
	line string
	dir  string
}

// gitStatStoredDigest renders a bare stat block; false when input is not one
// or no directory is large enough to group.
func gitStatStoredDigest(input []byte) ([]byte, bool) {
	if !isGitStatOnly(input) {
		return nil, false
	}
	lines := strings.Split(strings.TrimSuffix(string(input), "\n"), "\n")
	summary := lines[len(lines)-1]
	var rows []gitStatRow
	files := map[string]int{}
	changes := map[string]int{}
	for _, l := range lines[:len(lines)-1] {
		m := reGitStatFile.FindStringSubmatch(l)
		dir := path.Dir(m[1])
		if dir == "." || strings.Contains(m[1], "=>") {
			dir = ""
		}
		n, _ := strconv.Atoi(m[2]) // a binary row counts 0
		rows = append(rows, gitStatRow{line: " " + m[1] + " | " + m[2] + binTail(l, m[2]), dir: dir})
		if dir != "" {
			files[dir]++
			changes[dir] += n
		}
	}
	var groups, singles []string
	seen := map[string]bool{}
	for _, r := range rows {
		if r.dir == "" || files[r.dir] < gitStatDigestGroup {
			singles = append(singles, r.line)
			continue
		}
		if !seen[r.dir] {
			seen[r.dir] = true
			groups = append(groups, fmt.Sprintf(" %s/ (%d files, ~%d changes)", r.dir, files[r.dir], changes[r.dir]))
		}
	}
	if len(groups) == 0 {
		return nil, false
	}
	out := append(append(groups, singles...), summary)
	return []byte(strings.Join(out, "\n") + "\n"), true
}
