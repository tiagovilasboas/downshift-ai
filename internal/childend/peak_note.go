// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package childend

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// peakNote is the large-context note of a child whose largest turn read more
// than the threshold, "" when there is none to give: a peak not reported (0), or
// one already over it at an earlier stop (before), which was told then.
func peakNote(ce hookport.ChildEnd, before int64) string {
	if peak := ce.PeakContextTokens; contextpeak.NudgeOn() && contextpeak.Over(peak) && !contextpeak.Over(before) {
		return contextpeak.SubagentNote(peak)
	}
	return ""
}

// endLine is the one line shown for a child's stop. The child-end line is shown
// at its first stop, with the note joined by the line's own separator; a later
// stop shows only the note, when the peak first crosses there.
func endLine(line, note string, later bool) string {
	switch {
	case later:
		return note
	case line == "" || note == "":
		return line
	}
	return line + " · " + strings.TrimPrefix(note, "downshift: ")
}
