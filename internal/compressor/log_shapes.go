// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
)

// logShapeMin is the fewest lines of one shape that fold into a count line.
const logShapeMin = 3

type logShapeGroup struct {
	example     string
	count       int
	first, last int // indexes in the read
}

// summarizeLogShapes is the view of a log whose lines repeat in shape but
// interleave (levels and workers alternate), so runs of consecutive lines are
// too short to collapse. Each shape seen logShapeMin times or more prints once,
// in first-seen order, as its count, its first line and the span of line
// numbers it covers. A line with a danger word, or of a rarer shape, prints
// whole with its line number. Blank lines fold with no line of their own. ok
// is false when nothing folds.
func summarizeLogShapes(lines []string, h CommandHint) (out []byte, ok bool) {
	shapes := make([]string, len(lines))
	groups := map[string]*logShapeGroup{}
	var order []*logShapeGroup
	for i, l := range lines {
		if strings.TrimSpace(l) == "" || reDangerWord.MatchString(l) {
			continue
		}
		shapes[i] = logShape(l)
		g := groups[shapes[i]]
		if g == nil {
			g = &logShapeGroup{example: l, first: i}
			groups[shapes[i]] = g
			order = append(order, g)
		}
		g.count++
		g.last = i
	}
	first := max(h.First, 1)
	var head, kept strings.Builder
	folded := 0
	for _, g := range order {
		if g.count >= logShapeMin {
			fmt.Fprintf(&head, "%dx %s (lines %d-%d)\n", g.count, cutLine(g.example), first+g.first, first+g.last)
			folded += g.count
		}
	}
	for i, l := range lines {
		switch {
		case strings.TrimSpace(l) == "":
			folded++
		case shapes[i] == "" || groups[shapes[i]].count < logShapeMin:
			fmt.Fprintf(&kept, "%d: %s\n", first+i, l)
		}
	}
	if folded == 0 {
		return nil, false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "[downshift log: %d lines; each line below with a count stands for that many of its shape]\n", len(lines))
	b.WriteString(head.String())
	b.WriteString(kept.String())
	fmt.Fprintf(&b, "[downshift read: %d of %d lines folded; full text: %s]\n", folded, len(lines), fullTextCommand(h, first, len(lines)))
	return []byte(b.String()), true
}
