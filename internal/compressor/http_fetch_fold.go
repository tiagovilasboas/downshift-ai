// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
)

// A log streamed past the hold limit repeats itself: thousands of lines that
// differ only in a timestamp, a counter or an id. logFold reads the lines as
// they arrive and keeps one entry per run of lines that are equal once their
// numbers and hex ids are masked and whose HTTP status is of one class, so the view shows the first line of a run
// and "(×N similar)", plus one line counting the log levels. A line that holds
// a failure word is never part of a run: it is kept whole (cut to
// fetchDangerLineMax), as the head and tail view keeps it.

// foldMaxEntries is the most entries kept; past it the text is not log-shaped
// and the head and tail view is the one shown.
const foldMaxEntries = 40

// foldLevelWindow is how many leading bytes of a line are searched for a level.
const foldLevelWindow = 64

// foldLevels are the levels counted, most severe first.
var foldLevels = []string{"FATAL", "CRITICAL", "ERROR", "WARN", "INFO", "DEBUG", "TRACE"}

type foldEntry struct {
	line string
	n    int // lines in the run, the first included
}

type logFold struct {
	entries  []foldEntry
	shape    string // masked shape of the open run; "" when none
	overflow bool
	more     int // failure lines past fetchMaxDanger, not shown
	danger   int
	levels   map[string]int
	lines    int // non-empty lines read
	leveled  int // of them, lines with a level
}

// add reads one line; hit says it holds a failure word.
func (f *logFold) add(line []byte, hit bool) {
	if len(line) == 0 && !hit {
		return
	}
	f.lines++
	if lv := lineLevel(line); lv != "" {
		f.leveled++
		if f.levels == nil {
			f.levels = map[string]int{}
		}
		f.levels[lv]++
	}
	if f.overflow {
		return
	}
	if hit {
		f.shape = ""
		if f.danger >= fetchMaxDanger {
			f.more++
			return
		}
		f.danger++
		f.push(foldEntry{line: string(line), n: 1})
		return
	}
	s := withStatusClass(maskLine(line), line)
	if s == f.shape && len(f.entries) > 0 {
		f.entries[len(f.entries)-1].n++
		return
	}
	f.shape = s
	f.push(foldEntry{line: string(line), n: 1})
}

func (f *logFold) push(e foldEntry) {
	if len(f.entries) >= foldMaxEntries {
		f.overflow = true
		return
	}
	f.entries = append(f.entries, e)
}

// usable reports whether the fold is worth showing: at least half the lines
// carry a log level, it stayed within foldMaxEntries and at least one run folded lines.
func (f *logFold) usable() bool {
	if f.overflow || f.leveled*2 < f.lines {
		return false
	}
	for _, e := range f.entries {
		if e.n > 1 {
			return true
		}
	}
	return false
}

// write writes the entries and the level line; it returns the body bytes shown.
func (f *logFold) write(b *strings.Builder) int {
	shown := 0
	for _, e := range f.entries {
		b.WriteString(e.line + "\n")
		shown += len(e.line) + 1
		if e.n > 1 {
			fmt.Fprintf(b, "(×%d similar)\n", e.n-1)
		}
	}
	if f.more > 0 {
		fmt.Fprintf(b, "[... %s with a failure word not shown ...]\n", pluralCount(f.more, "more line", "more lines"))
	}
	var parts []string
	for _, lv := range foldLevels {
		if c := f.levels[lv]; c > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", c, lv))
		}
	}
	b.WriteString("levels: " + strings.Join(parts, ", ") + "\n")
	return shown
}

// lineLevel names the log level in the first bytes of line, "" when none.
func lineLevel(line []byte) string {
	w := line[:min(len(line), foldLevelWindow)]
	for i := 0; i < len(w); {
		if !isAlnum(w[i]) {
			i++
			continue
		}
		j := i
		for j < len(w) && isAlnum(w[j]) {
			j++
		}
		switch strings.ToUpper(string(w[i:j])) {
		case "FATAL":
			return "FATAL"
		case "CRITICAL", "CRIT":
			return "CRITICAL"
		case "ERROR", "ERR":
			return "ERROR"
		case "WARN", "WARNING":
			return "WARN"
		case "INFO":
			return "INFO"
		case "DEBUG":
			return "DEBUG"
		case "TRACE":
			return "TRACE"
		}
		i = j
	}
	return ""
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// maskLine is line with every run of digits, and every hex token of eight or
// more characters with a digit in it, replaced by '#'.
func maskLine(line []byte) string {
	out := make([]byte, 0, len(line))
	for i := 0; i < len(line); {
		c := line[i]
		if !isAlnum(c) {
			out = append(out, c)
			i++
			continue
		}
		j, hex, digit := i, true, false
		for j < len(line) && isAlnum(line[j]) {
			hex = hex && isHexDigit(line[j])
			digit = digit || line[j] <= '9'
			j++
		}
		if hex && digit && j-i >= 8 {
			out = append(out, '#')
			i = j
			continue
		}
		for ; i < j; i++ {
			if line[i] >= '0' && line[i] <= '9' {
				if len(out) == 0 || out[len(out)-1] != '#' {
					out = append(out, '#')
				}
			} else {
				out = append(out, line[i])
			}
		}
	}
	return string(out)
}
