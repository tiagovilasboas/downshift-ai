// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package childend

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// withPeakNote adds the large-context note to the child-end line of a child
// whose largest turn read more than the threshold. It rides the line, so it is
// computed for every harness that reports the peak, shown where the line is
// shown (CanShowChildLine) and at most once per child, like the line itself.
// The line stays one line: the note joins it with the line's own separator.
func withPeakNote(line string, ce hookport.ChildEnd) string {
	peak := ce.PeakContextTokens
	if line == "" || peak <= 0 || !contextpeak.NudgeOn() || !contextpeak.Over(peak) {
		return line
	}
	if caps, _ := core.CapsFor(ce.Harness); !caps.ReportsContextPeak() {
		return line
	}
	return line + " · " + strings.TrimPrefix(contextpeak.SubagentNote(peak), "downshift: ")
}
