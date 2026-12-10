// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"strings"
)

// NetArithmeticText is the net as a sum a reader can check on its face:
// "gross cut 22,174,480 B − read back 2,000,240 B (of 2,034,018 B read back;
// 33,778 B the harness default hid anyway, not charged) − added context
// 21,878 B − over the harness default 499,742 B − not found 2,660,449 B − unverified 408,229 B = net 17,083,684 B".
// Every subtracted term is printed, zero terms are left out, and the printed
// terms add up to SavedBytes exactly (the gross cut identity). "" when there
// was no cut and nothing subtracted.
func NetArithmeticText(c Compactor) string {
	charged := c.RetrievedBytes - c.RetrievedPastCapBytes
	if c.GrossCutBytes == 0 && charged == 0 && c.AddedBytes == 0 && c.OverBaselineBytes == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "gross cut %s B", groupDigits(c.GrossCutBytes))
	if charged != 0 {
		fmt.Fprintf(&b, " − read back %s B", groupDigits(charged))
		if c.RetrievedPastCapBytes > 0 {
			fmt.Fprintf(&b, " (of %s B read back; %s B the harness default hid anyway, not charged)",
				groupDigits(c.RetrievedBytes), groupDigits(c.RetrievedPastCapBytes))
		}
	}
	for _, t := range []struct {
		label string
		n     int64
	}{{"added context", c.AddedBytes}, {"over the harness default", c.OverBaselineBytes}, {"not found", c.NotHonoredBytes}, {"unverified", c.UnverifiedBytes}} {
		if t.n != 0 {
			fmt.Fprintf(&b, " − %s %s B", t.label, groupDigits(t.n))
		}
	}
	fmt.Fprintf(&b, " = net %s B", groupDigits(c.SavedBytes))
	return b.String()
}
