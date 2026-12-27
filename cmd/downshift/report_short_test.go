// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
)

// The default report answers "how much, and what next" and names the flag that
// prints the rest; no breakdown is in it, in either format.
func TestReportShort_IsTheDefault(t *testing.T) {
	whyFixtureEnv(t)
	seedCompactorAndQuota(t)
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{nil, []string{"# Downshift report (", "## Summary", "## Next steps", "## Compaction savings per harness"}},
		{[]string{"--text"}, []string{"Downshift report (", "NEXT STEPS", "Tokens are an estimate: "}},
	} {
		args := append([]string{"--days=0"}, tc.args...)
		short := runReportOut(t, args...)
		full := runReportOut(t, append(args, "--full")...)
		for _, w := range append(tc.want, "downshift report --full") {
			if !strings.Contains(short, w) {
				t.Errorf("%v lacks %q:\n%s", args, w, short)
			}
		}
		for _, gone := range []string{"Efficiency per harness", "EFFICIENCY", "By family", "Quota used", "QUOTA USED"} {
			if strings.Contains(short, gone) {
				t.Errorf("%v still prints %q:\n%s", args, gone, short)
			}
		}
		if s, f := strings.Count(short, "\n"), strings.Count(full, "\n"); s >= f {
			t.Errorf("%v: short report has %d lines, full has %d", args, s, f)
		}
	}
}

// With nothing in the window the short report says so instead of leaving a gap.
func TestReportShort_EmptyWindow(t *testing.T) {
	endEnv(t)
	for _, args := range [][]string{{"--markdown"}, {"--text"}} {
		if out := runReportOut(t, args...); !strings.Contains(out, noReportData) {
			t.Errorf("%v lacks the empty line:\n%s", args, out)
		}
	}
}
