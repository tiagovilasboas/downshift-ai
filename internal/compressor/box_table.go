// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// boxPart is one piece of output drawn with box characters (pnpm outdated,
// pnpm audit): a line outside any box, kept as printed, or one box. A box is
// its rows; a row is its cells; a cell is the text of its lines, trimmed, with
// an empty string where the cell has a blank line.
type boxPart struct {
	line string
	rows [][][]string
}

// isBox reports whether the part is a box rather than a plain line.
func (p boxPart) isBox() bool { return p.rows != nil }

// parseBoxes splits lines into plain lines and boxes. A box opens with "┌",
// its rows are separated by "├" lines and it closes with "└"; every line in
// between is "│ cell │ cell │" with the same number of cells. Anything else
// inside a box, or a box left open, is a shape it does not know: ok is false.
func parseBoxes(lines []string) (parts []boxPart, ok bool) {
	var box [][][]string
	var row [][]string
	inBox := false
	closeRow := func() {
		if row != nil {
			box = append(box, row)
			row = nil
		}
	}
	for _, l := range lines {
		switch {
		case !inBox && strings.HasPrefix(l, "┌"):
			inBox, box = true, [][][]string{}
		case !inBox:
			parts = append(parts, boxPart{line: l})
		case strings.HasPrefix(l, "├"):
			closeRow()
		case strings.HasPrefix(l, "└"):
			closeRow()
			parts = append(parts, boxPart{rows: box})
			inBox = false
		case strings.HasPrefix(l, "│") && strings.HasSuffix(l, "│") && len(l) > len("│"):
			cells := strings.Split(l, "│")
			cells = cells[1 : len(cells)-1]
			if row == nil {
				row = make([][]string, len(cells))
			}
			if len(cells) != len(row) || (len(box) > 0 && len(cells) != len(box[0])) {
				return nil, false
			}
			for i, c := range cells {
				row[i] = append(row[i], strings.TrimSpace(c))
			}
		default:
			return nil, false
		}
	}
	return parts, !inBox
}

// boxCellText joins a cell's lines: a wrapped line continues with a space, a
// blank line separates entries (pnpm audit's paths), which join with "; ".
func boxCellText(lines []string) string {
	var entries []string
	cur := ""
	for _, l := range append(lines, "") {
		switch {
		case l == "" && cur != "":
			entries = append(entries, cur)
			cur = ""
		case l == "":
		case cur == "":
			cur = l
		default:
			cur += " " + l
		}
	}
	return strings.Join(entries, "; ")
}
