// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
)

// The view of `ls -R`. ls prints blocks separated by a blank line: a "dir:"
// header (the first block may have none) and one name per line, or `ls -l`
// rows under -lR. The view drops the blank lines and keeps every header line
// as printed. A block of names becomes one line, the names joined by a space,
// and a run of names that share a prefix is written once in shell brace form:
//
//	internal/compressor:
//	balance{.go,_bytes.go,_test.go} ctest{.go,_test.go} danger.go
//
// A name that holds a space, a tab, a quote, a brace or a comma, or that ends
// in ":", is written in single quotes and never grouped. To decode: a line
// that ends in ":" is a header; any other line is split on the spaces outside
// quotes, a quoted name is read as is and a bare one is brace-expanded. A
// -lR block keeps the condensed `ls -l` rows of compressLs, one per line. The
// . and .. entries are dropped, as in compressLs. Nothing else is: no danger
// gate is needed, as in compressFind. A blank line inside a block, a block
// after the first with no header, a name with a single quote, a long row whose
// name ends in ":", a mix of long rows and names, or a carriage return leaves
// the output whole.
func compressLsRecursive(input []byte) ([]byte, bool, string) {
	text := strings.TrimSuffix(string(input), "\n")
	if text == "" || strings.ContainsRune(text, '\r') {
		return input, false, "ls_recursive_unrecognized_preserved"
	}
	var out []string
	for k, block := range strings.Split(text, "\n\n") {
		lines := strings.Split(block, "\n")
		if strings.HasSuffix(lines[0], ":") {
			out = append(out, lines[0])
			lines = lines[1:]
		} else if k > 0 {
			return input, false, "ls_recursive_unrecognized_preserved"
		}
		body, ok := lsRecursiveBody(lines)
		if !ok {
			return input, false, "ls_recursive_unrecognized_preserved"
		}
		out = append(out, body...)
	}
	res := []byte(strings.Join(out, "\n") + "\n")
	if len(res) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return res, true, "ls -R blocks, names brace-grouped"
}

// lsRecursiveBody is the view of the lines under one header: nothing for an
// empty directory, the condensed rows of a long block, or one line of names.
func lsRecursiveBody(lines []string) ([]string, bool) {
	if len(lines) == 0 {
		return nil, true
	}
	if reLsTotal.MatchString(lines[0]) || reLsRow.MatchString(lines[0]) {
		rows, ok := condenseLongRows(lines)
		for _, r := range rows {
			if strings.HasSuffix(r, ":") {
				return nil, false
			}
		}
		return rows, ok
	}
	var tokens, run []string
	flush := func() {
		tokens = append(tokens, braceGroup(run)...)
		run = run[:0]
	}
	for _, name := range lines {
		switch {
		case name == "" || reLsRow.MatchString(name) || strings.ContainsRune(name, '\''):
			return nil, false
		case name == "." || name == "..":
		case strings.ContainsAny(name, " \t\"{},") || strings.HasSuffix(name, ":"):
			flush()
			tokens = append(tokens, "'"+name+"'")
		default:
			run = append(run, name)
		}
	}
	flush()
	if len(tokens) == 0 {
		return nil, true
	}
	return []string{strings.Join(tokens, " ")}, true
}

const (
	bracePrefixMin = 3   // shortest prefix written once
	braceRunMax    = 512 // most names one group scans, so a long run stays linear
	braceWordSeps  = "._-"
)

// braceGroup writes names, in order, with each run of neighbours that share a
// prefix as prefix{rest,rest}. The prefix ends at a word edge (after or before
// ".", "_" or "-") so a name is not cut inside a word; a run is grouped only
// when that saves bytes. names hold no space, quote, brace or comma.
func braceGroup(names []string) []string {
	var out []string
	for i := 0; i < len(names); {
		end, cut, best := i+1, 0, 0
		p := len(names[i])
		for j := i + 1; j < len(names) && j-i < braceRunMax; j++ {
			p = min(p, commonPrefixLen(names[i], names[j]))
			if p < bracePrefixMin {
				break
			}
			q := wordEdge(names[i], names[j], p)
			if gain := (j-i)*q - 2; q >= bracePrefixMin && gain > best {
				end, cut, best = j+1, q, gain
			}
		}
		if best == 0 {
			out = append(out, names[i])
			i++
			continue
		}
		rests := make([]string, 0, end-i)
		for _, n := range names[i:end] {
			rests = append(rests, n[cut:])
		}
		out = append(out, names[i][:cut]+"{"+strings.Join(rests, ",")+"}")
		i = end
	}
	return out
}

// commonPrefixLen is the length of the byte prefix a and b share.
func commonPrefixLen(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

// wordEdge is the longest prefix length up to p that ends after a separator,
// or before one (or at the end) in both first and last; 0 when none does.
func wordEdge(first, last string, p int) int {
	edge := func(s string, q int) bool { return q == len(s) || strings.IndexByte(braceWordSeps, s[q]) >= 0 }
	for q := p; q > 0; q-- {
		if strings.IndexByte(braceWordSeps, first[q-1]) >= 0 || (edge(first, q) && edge(last, q)) {
			return q
		}
	}
	return 0
}
