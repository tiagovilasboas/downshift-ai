// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"strconv"
)

// ShownBytes is what the harnesses would have shown of the runs' output by
// default, the base of every cut share; the raw bytes when no baseline was
// computed (a Compactor built by hand).
func (c Compactor) ShownBytes() int64 {
	if c.BaselineBytes > 0 {
		return c.BaselineBytes
	}
	return c.RawBytes
}

// BaselineText is the one phrase every surface prints beside the saved figure:
// what it is measured against (the harness's default output limit, named),
// the uncapped figure it replaces when it differs, and the runs that emitted more than that
// default. "" when no row had a known limit.
func BaselineText(c Compactor) string {
	l := c.Limit
	if l.InlineBytes <= 0 && !c.LimitMixed {
		return ""
	}
	text := "saved is measured against what each harness shows by default"
	if !c.LimitMixed {
		over := l.OverflowBytes
		if over <= 0 {
			over = l.InlineBytes
		}
		text = fmt.Sprintf("saved is measured against the harness default (output whole up to %s B, else %s B shown)",
			groupDigits(l.InlineBytes), groupDigits(over))
	}
	if c.UncappedSavedBytes != c.SavedBytes {
		text += fmt.Sprintf("; against the whole raw output it would be %s", FormatBytes(c.UncappedSavedBytes))
	}
	if c.OverBaselineRuns > 0 {
		text += fmt.Sprintf("; %d runs emitted %s more than the default (subtracted)", c.OverBaselineRuns, FormatBytes(c.OverBaselineBytes))
	}
	return text
}

// prefixed is " · " + s, or "" when s is empty.
func prefixed(s string) string {
	if s == "" {
		return ""
	}
	return " · " + s
}

// groupDigits writes n with comma thousands separators: 30000 -> "30,000".
func groupDigits(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := n < 0
	if neg {
		s = s[1:]
	}
	out := ""
	for len(s) > 3 {
		out = "," + s[len(s)-3:] + out
		s = s[:len(s)-3]
	}
	if neg {
		s = "-" + s
	}
	return s + out
}
