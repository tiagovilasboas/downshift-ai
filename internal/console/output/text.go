// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package output

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/tiagovilasboas/downshift-ai/internal/console/shared/theme"
)

// minTextWidth keeps wrapped text readable in a very narrow window.
const minTextWidth = 20

// TextWidth is how many cells of a pane width cells wide hold output text.
func TextWidth(width int) int { return max(width-2, 1) }

// wrapLines breaks every line wider than width onto continuation lines. Nothing
// is cut: a continuation starts under the column it belongs to, and keeps the
// tree gutter of the line above.
func wrapLines(lines []string, width int) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if lipgloss.Width(l) <= width {
			out = append(out, l)
			continue
		}
		at := hangAt(l, width)
		head, pad := l[:at], gutter(l[:at])
		for i, part := range strings.Split(lipgloss.Wrap(l[at:], width-lipgloss.Width(head), " "), "\n") {
			if i > 0 {
				head = pad
			}
			out = append(out, head+part)
		}
	}
	return out
}

// hangAt is the byte offset where the text that wraps begins: the last column,
// marked by two spaces, that leaves the text half the width, else the first
// character after the indent and the tree marks.
func hangAt(l string, width int) int {
	at := len(l) - len(strings.TrimLeft(l, " "+treeMarks))
	if width-lipgloss.Width(l[:at]) < minTextWidth {
		return 0
	}
	for i := at + 2; i < len(l); i++ {
		if l[i] != ' ' && l[i-1] == ' ' && l[i-2] == ' ' && lipgloss.Width(l[:i]) <= width/2 {
			at = i
		}
	}
	return at
}

// treeMarks draw the branches of the session tree.
const treeMarks = "│├└─"

// gutter is what a continuation line shows under head: the branches that go on
// below, and blanks for the rest.
func gutter(head string) string {
	return strings.Map(func(r rune) rune {
		if r == '│' || r == '├' {
			return '│'
		}
		return ' '
	}, head)
}

// paint colours the state symbol that opens a line and the "fix:" label, the
// two marks every Downshift command prints the same way. The text itself stays
// as the command wrote it.
func paint(t theme.Theme, line string) string {
	body := strings.TrimLeft(line, " ")
	pad := line[:len(line)-len(body)]
	for _, m := range []struct {
		mark  string
		style lipgloss.Style
	}{
		{theme.SymOK + " ", t.OK}, {theme.SymWarn + " ", t.Warn}, {theme.SymFail + " ", t.Fail}, {"fix: ", t.Accent},
	} {
		if rest, ok := strings.CutPrefix(body, m.mark); ok {
			return pad + m.style.Render(strings.TrimSuffix(m.mark, " ")) + " " + rest
		}
	}
	return line
}
