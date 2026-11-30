// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

const (
	grepBlockMinBytes = 1 << 10 // smallest output the fold reads
	grepBlockMinRows  = 8       // shortest run of rows that is folded
	grepBlockMinGain  = 0.10    // smallest saving, as a share of the input
	grepBlockIndent   = "  "
)

// reGrepNumbered matches a `path:line:text` row. The path has no space and
// holds a dot or a separator (checked by the caller); a Windows drive prefix
// is part of it.
var reGrepNumbered = lazyre.New(`^((?:[A-Za-z]:)?[^:\s]+):(\d+:.*)$`)

// grepRow is one `path:line:text` row: rest is `line:text`.
type grepRow struct{ path, rest string }

// FoldGrepBlocks folds each run of 8 or more consecutive `path:line:text` rows
// inside any shell output (a compound command prints file text, then rows),
// with no loss. Every other line is copied as it was. Output of one block:
//
//	internal/x/        the directory all its paths share, when that is shorter
//	  a.go:            a path with several consecutive rows, written once
//	    12:text        its rows, as `line:text`
//	  b.go:7:text      a path with one row stays on one line
//
// To decode, prefix each row with its path header and each path with the
// directory header. Rows keep their order, number and whole text (a danger
// word too: nothing is cut). A block followed by an indented line is left
// alone, since that line would read as part of it. It reports false under
// 1 KiB, with a carriage return, or when the saving is under 10%.
func FoldGrepBlocks(data []byte) ([]byte, bool) {
	if len(data) < grepBlockMinBytes || len(data) > MaxProcessableBytes || bytes.IndexByte(data, '\r') >= 0 {
		return data, false
	}
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); {
		var rows []grepRow
		j := i
		for ; j < len(lines); j++ {
			m := reGrepNumbered.FindStringSubmatch(lines[j])
			if m == nil || !strings.ContainsAny(m[1], `./\`) {
				break
			}
			rows = append(rows, grepRow{m[1], m[2]})
		}
		if j == i {
			out = append(out, lines[i])
			i++
			continue
		}
		indentedNext := j < len(lines) && lines[j] != "" && (lines[j][0] == ' ' || lines[j][0] == '\t')
		if len(rows) >= grepBlockMinRows && !indentedNext {
			out = append(out, foldGrepBlock(rows)...)
		} else {
			out = append(out, lines[i:j]...)
		}
		i = j
	}
	res := strings.Join(out, "\n")
	if float64(len(data)-len(res)) < grepBlockMinGain*float64(len(data)) {
		return data, false
	}
	return []byte(res), true
}

// foldGrepBlock writes one block under its shared directory, or with whole
// paths when that is shorter (a short directory costs more indent than it saves).
func foldGrepBlock(rows []grepRow) []string {
	whole := groupGrepRows(rows, "")
	dir := parentDir(rows[0].path)
	for _, r := range rows {
		for dir != "" && !strings.HasPrefix(r.path, dir) {
			dir = parentDir(dir[:len(dir)-1])
		}
	}
	if dir == "" {
		return whole
	}
	under := groupGrepRows(rows, dir)
	if len(strings.Join(under, "\n")) < len(strings.Join(whole, "\n")) {
		return under
	}
	return whole
}

// groupGrepRows writes rows with each run of one path under a `path:` header;
// a non-empty dir is written first and cut from every path.
func groupGrepRows(rows []grepRow, dir string) []string {
	var out []string
	indent := ""
	if dir != "" {
		out, indent = append(out, dir), grepBlockIndent
	}
	for i := 0; i < len(rows); {
		j := i + 1
		for j < len(rows) && rows[j].path == rows[i].path {
			j++
		}
		name := indent + rows[i].path[len(dir):] + ":"
		if j-i == 1 {
			out = append(out, name+rows[i].rest)
		} else {
			out = append(out, name)
			for _, r := range rows[i:j] {
				out = append(out, indent+grepBlockIndent+r.rest)
			}
		}
		i = j
	}
	return out
}
