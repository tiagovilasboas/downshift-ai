// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"path"
	"sort"
	"strings"
	"unicode/utf8"
)

// Caps of the grouped-search stored digest. CCR keeps the full rows, so the
// digest only has to say where the matches are: on a 727-match search over
// 121 files, 6 directories, 3 files each and 2 rows of about 100 bytes keep it
// near 2.5 KB (the grouped form is 15 KB), enough to pick the next narrower
// search. A flat tree such as the bench case lands near 1.6 KB.
const (
	grepDigestDirs     = 6
	grepDigestFiles    = 3
	grepDigestRows     = 2
	grepDigestRowBytes = 100
)

type grepDigestFile struct {
	name   string // base name
	rows   []string
	danger []string
}

type grepDigestDir struct {
	name    string
	files   []*grepDigestFile
	matches int
}

// grepStoredDigest is the per-directory summary of grep -rn rows (FormatGrep),
// printed only once CCR stored the raw output: the totals, then the largest
// directories with their top files and first rows. In a file the rows with a
// danger word come first and print whole (never cut); the ones the caps leave
// out are counted on the last line, as a search for a common word has
// hundreds (a test named for a failure is one). It reports false when
// a line is not a file:line:text row or the grouped form fits
// StoredDigestBudget.
func grepStoredDigest(input []byte) ([]byte, bool) {
	g := newMatchGroups()
	for _, line := range commandLines(input) {
		m := reGrepMatch.FindStringSubmatch(line)
		if m == nil {
			return nil, false
		}
		g.add(m[1], m[2]+": "+strings.TrimLeft(m[3], " \t"))
	}
	if len(g.files) == 0 || len(g.render()) <= StoredDigestBudget {
		return nil, false
	}
	dirs := map[string]*grepDigestDir{}
	total := 0
	for _, f := range g.files {
		dn := path.Dir(f)
		d := dirs[dn]
		if d == nil {
			d = &grepDigestDir{name: dn}
			dirs[dn] = d
		}
		df := &grepDigestFile{name: path.Base(f)}
		for _, r := range g.rows[f] {
			if keepLineRaw(r) || keepLineRaw(f) {
				df.danger = append(df.danger, r)
			} else {
				df.rows = append(df.rows, r)
			}
		}
		n := len(g.rows[f])
		d.matches += n
		total += n
		d.files = append(d.files, df)
	}
	list := make([]*grepDigestDir, 0, len(dirs))
	for _, d := range dirs {
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].matches != list[j].matches {
			return list[i].matches > list[j].matches
		}
		return list[i].name < list[j].name
	})
	var b strings.Builder
	fmt.Fprintf(&b, "%d matches in %d files\n", total, len(g.files))
	shown, hiddenFiles, hiddenMatches, hiddenDanger := 0, 0, 0, 0
	for _, d := range list {
		if shown >= grepDigestDirs {
			hiddenFiles += len(d.files)
			hiddenMatches += d.matches
			hiddenDanger += d.dangerRows()
			continue
		}
		shown++
		hiddenDanger += d.write(&b)
	}
	if left := len(list) - shown; left > 0 {
		fmt.Fprintf(&b, "... %d more directories (%d matches in %d files)\n", left, hiddenMatches, hiddenFiles)
	}
	if hiddenDanger > 0 {
		fmt.Fprintf(&b, "%d rows with danger words are not shown above\n", hiddenDanger)
	}
	return []byte(b.String()), true
}

// dangerRows counts the rows of the directory that carry a danger word.
func (d *grepDigestDir) dangerRows() int {
	n := 0
	for _, f := range d.files {
		n += len(f.danger)
	}
	return n
}

// write prints the directory line, then its top files (by match count, ties
// by name). Of a file's rows the ones with a danger word come first and print
// whole. It returns the danger rows it did not print.
func (d *grepDigestDir) write(b *strings.Builder) int {
	fmt.Fprintf(b, "%s/ (%d matches in %d files)\n", d.name, d.matches, len(d.files))
	sort.Slice(d.files, func(i, j int) bool {
		ni, nj := len(d.files[i].rows)+len(d.files[i].danger), len(d.files[j].rows)+len(d.files[j].danger)
		if ni != nj {
			return ni > nj
		}
		return d.files[i].name < d.files[j].name
	})
	shown, hidden := 0, 0
	for i, f := range d.files {
		if i >= grepDigestFiles {
			hidden += len(f.danger)
			continue
		}
		shown++
		fmt.Fprintf(b, " %s (%d)\n", f.name, len(f.rows)+len(f.danger))
		for k, r := range f.danger {
			if k >= grepDigestRows {
				hidden++
				continue
			}
			b.WriteString("  " + r + "\n")
		}
		for k := len(f.danger); k < grepDigestRows && k-len(f.danger) < len(f.rows); k++ {
			b.WriteString("  " + cutRow(f.rows[k-len(f.danger)], grepDigestRowBytes) + "\n")
		}
	}
	if left := len(d.files) - shown; left > 0 {
		fmt.Fprintf(b, " ... %d more files\n", left)
	}
	return hidden
}

// cutRow shortens a row to n bytes on a rune boundary, with an ellipsis.
func cutRow(r string, n int) string {
	if len(r) <= n {
		return r
	}
	for n > 0 && !utf8.RuneStart(r[n]) {
		n--
	}
	return r[:n] + "..."
}
