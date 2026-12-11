// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"
)

const (
	grepContextMinGain = 0.10 // smallest saving, as a share of the input
	grepContextMinRun  = 2    // fewest rows of one path that get a header
	grepContextIndent  = "  "
	grepContextSep     = "--"
)

// grepContextLine is one line of `grep -n -A/-B/-C` (or rg -n -C) output: a
// match row `path:N:text`, a context row `path-N-text`, the group separator
// `--`, or any other line (ok false).
type grepContextLine struct {
	path, entry string // entry is `N:text` or `N-text`
	sep, ok     bool
}

// GroupGrepContext groups the rows of numbered grep output with context
// lines (-A, -B, -C), which repeat the file path on every match and context
// row, under one header per run of rows of the same file. Output:
//
//	internal/x.go:    the path of a run of two or more rows, written once
//	  10-ctx          its context rows as `N-text`
//	  11:match        its match rows as `N:text`
//	  --              a separator between two blocks of the same file
//	--                a separator between files stays as it was
//
// To decode, prefix each indented row with its header's path (`path` + row
// for `N:`, `path-` + row for `N-`) and turn an indented `--` back into `--`.
// Nothing is cut: every number, every match and context text (a danger word
// too) and every separator survives, in order. A context row counts only when
// its path also prints a match row, so a path holding `-N-` is never misread.
// It reports false with a carriage return or an indented line (either would
// make the decoding ambiguous), without any context row or separator, when
// under 80% of the non-empty lines are rows or separators, or when the saving
// is under 10%.
func GroupGrepContext(data []byte) ([]byte, bool) {
	if len(data) == 0 || len(data) > MaxProcessableBytes || bytes.IndexByte(data, '\r') >= 0 {
		return data, false
	}
	lines := strings.Split(string(data), "\n")
	parsed, ok := parseGrepContext(lines)
	if !ok {
		return data, false
	}
	out := renderGrepContext(lines, parsed)
	if float64(len(data)-len(out)) < grepContextMinGain*float64(len(data)) {
		return data, false
	}
	return []byte(out), true
}

// parseGrepContext reads every line against the match paths of the whole
// output. It reports false unless the output is context-shaped: at least one
// context row or separator and 80% of the non-empty lines read.
func parseGrepContext(lines []string) ([]grepContextLine, bool) {
	known := map[string]bool{}
	for _, l := range lines {
		if m := reGrepNumbered.FindStringSubmatch(l); m != nil && strings.ContainsAny(m[1], `./\`) {
			known[m[1]] = true
		}
	}
	if len(known) == 0 {
		return nil, false
	}
	parsed := make([]grepContextLine, len(lines))
	nonEmpty, shaped, context := 0, 0, false
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		nonEmpty++
		switch {
		case l == grepContextSep:
			parsed[i] = grepContextLine{sep: true, ok: true}
			context = true
		case indented(l):
			// An indented line would read as part of a group: grep output
			// has none, so the output is not grep's.
			return nil, false
		default:
			if m := reGrepNumbered.FindStringSubmatch(l); m != nil && known[m[1]] {
				parsed[i] = grepContextLine{path: m[1], entry: m[2], ok: true}
			} else if p, rest, found := contextRowPath(l, known); found {
				parsed[i] = grepContextLine{path: p, entry: rest, ok: true}
				context = true
			}
		}
		if parsed[i].ok {
			shaped++
		}
	}
	return parsed, context && float64(shaped) >= grepMinShare*float64(nonEmpty)
}

// contextRowPath splits a context row `path-N-text` whose path is in known.
// It tries every dash, so a path that itself holds `-N-` still splits at the
// right place; rest is `N-text`.
func contextRowPath(line string, known map[string]bool) (path, rest string, ok bool) {
	for i := 1; i < len(line); i++ {
		if line[i] != '-' || !known[line[:i]] {
			continue
		}
		rest = line[i+1:]
		n := 0
		for n < len(rest) && rest[n] >= '0' && rest[n] <= '9' {
			n++
		}
		if n > 0 && n < len(rest) && rest[n] == '-' {
			return line[:i], rest, true
		}
	}
	return "", "", false
}

// grepContextRunEnd returns the end (exclusive) of the run of rows of the path
// at start: rows of that path, and separators with a row of it right after.
func grepContextRunEnd(lines []string, parsed []grepContextLine, start int) (end, rows int) {
	p := parsed[start].path
	end = start
	for end < len(lines) {
		switch {
		case parsed[end].ok && !parsed[end].sep && parsed[end].path == p:
			rows++
		case parsed[end].sep && end+1 < len(lines) && parsed[end+1].ok && !parsed[end+1].sep && parsed[end+1].path == p:
		default:
			return end, rows
		}
		end++
	}
	return end, rows
}

// renderGrepContext writes each run of two or more rows of one path under a
// header; every other line is copied as it was.
func renderGrepContext(lines []string, parsed []grepContextLine) string {
	var b strings.Builder
	for i := 0; i < len(lines); {
		if !parsed[i].ok || parsed[i].sep {
			b.WriteString(lines[i])
			i++
			if i < len(lines) {
				b.WriteByte('\n')
			}
			continue
		}
		end, rows := grepContextRunEnd(lines, parsed, i)
		grouped := rows >= grepContextMinRun
		if grouped {
			b.WriteString(parsed[i].path + ":\n")
		}
		for j := i; j < end; j++ {
			switch {
			case !grouped:
				b.WriteString(lines[j])
			case parsed[j].sep:
				b.WriteString(grepContextIndent + grepContextSep)
			default:
				b.WriteString(grepContextIndent + parsed[j].entry)
			}
			if j < len(lines)-1 {
				b.WriteByte('\n')
			}
		}
		i = end
	}
	return b.String()
}

// indented reports whether line starts with a space or a tab.
func indented(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
}
