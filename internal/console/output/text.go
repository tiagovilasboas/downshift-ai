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

// wrapLines breaks every line wider than width onto continuation lines that
// keep its indent. Nothing is cut.
func wrapLines(lines []string, width int) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if lipgloss.Width(l) <= width {
			out = append(out, l)
			continue
		}
		body := strings.TrimLeft(l, " ")
		pad := strings.Repeat(" ", len(l)-len(body))
		if width-len(pad) < minTextWidth {
			pad = ""
		}
		for _, part := range strings.Split(lipgloss.Wrap(body, width-len(pad), " "), "\n") {
			out = append(out, pad+part)
		}
	}
	return out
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
