// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"sort"
	"strings"
)

// findRootMark opens the header line of a grouped listing: the directory
// prefix every group shares, printed once. Its first word does not end in "/",
// so it never reads as a group line.
const findRootMark = "#root: "

// compressFindGrouped prints plain paths one line per directory:
// "dir/ name1 name2". Directories are sorted, names keep find's order and the
// directory prefix shared by every group is stated once on a header line. A
// "find: ..." diagnostic is kept verbatim after the groups. It reports false,
// and the caller keeps the tree, when any other line is not a plain path
// (-ls, -printf and -exec output, a name with a space), a path repeats or the
// result is not smaller than the input.
func compressFindGrouped(input []byte) ([]byte, bool) {
	groups := map[string][]string{}
	var errs []string
	seen := map[string]bool{}
	for _, p := range commandLines(input) {
		if strings.HasPrefix(p, "find: ") {
			errs = append(errs, p)
			continue
		}
		p = findDirPath(p)
		if seen[p] || !findPlainPath(p) {
			return nil, false
		}
		seen[p] = true
		dir, name := "", p
		if i := strings.LastIndexByte(p, '/'); i >= 0 {
			dir, name = p[:i+1], p[i+1:]
		}
		groups[dir] = append(groups[dir], name)
	}
	if len(groups) == 0 {
		return nil, false
	}
	if _, bare := groups[""]; bare {
		if _, dot := groups["./"]; dot {
			return nil, false // both would print as "./"
		}
	}
	dirs := make([]string, 0, len(groups))
	for d := range groups {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	root := commonDirPrefix(dirs)
	var b strings.Builder
	if root != "" {
		b.WriteString(findRootMark + root + "\n")
	}
	for _, d := range dirs {
		rel := strings.TrimPrefix(d, root)
		if rel == "" {
			rel = "./"
		}
		b.WriteString(rel)
		for _, n := range groups[d] {
			b.WriteByte(' ')
			b.WriteString(n)
		}
		b.WriteByte('\n')
	}
	for _, e := range errs {
		b.WriteString(e + "\n")
	}
	out := []byte(b.String())
	if len(out) >= len(input) {
		return nil, false
	}
	return out, true
}

// findPlainPath reports whether p is one path with no blank in it and no empty
// component, so "dir/ a b" can be split back into paths.
func findPlainPath(p string) bool {
	if p == "" || p == "/" || strings.ContainsAny(p, " \t\r") || strings.HasSuffix(p, "/") {
		return false
	}
	return !strings.Contains(strings.TrimPrefix(p, "/"), "//")
}

// commonDirPrefix is the longest whole-directory prefix (ending in "/") that
// every dir starts with, or "" when there is none. The leading "/" of an
// absolute path alone is not a prefix worth a header.
func commonDirPrefix(dirs []string) string {
	first, last := dirs[0], dirs[len(dirs)-1] // sorted: they bound the rest
	n := 0
	for i := 0; i < len(first) && i < len(last) && first[i] == last[i]; i++ {
		if first[i] == '/' {
			n = i + 1
		}
	}
	if p := first[:n]; p != "/" {
		return p
	}
	return ""
}
