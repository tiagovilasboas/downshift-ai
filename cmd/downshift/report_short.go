// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
)

// fullReportHint closes the default report: what it leaves out and how to get it.
const fullReportHint = "Every section (command families, uncut reasons, routing, efficiency, outcomes by agent, quota): downshift report --full"

// noReportData stands in for the summary when the window has nothing to sum up.
const noReportData = "No compaction or completed spawn in this window."

// printShortReport writes the default report: the headline, the summary, the
// next steps and, in markdown, the savings table per harness. The figures are
// the ones --full and --json carry; only the breakdowns are left out.
func printShortReport(w io.Writer, out reportOut, scope string, asText bool) {
	if asText {
		fmt.Fprintf(w, "Downshift report (%s)\n\n", scope)
		if line := out.Headline.Line(); line != "" {
			fmt.Fprintf(w, "%s\n\n", line)
		}
		fmt.Fprintf(w, "%s\n\n", reportBuildLine(out.Version, out.Commit))
		lines := reportHeadLines(out)
		for _, l := range lines {
			fmt.Fprintf(w, "- %s\n", l)
		}
		if len(lines) == 0 {
			fmt.Fprintln(w, noReportData)
		} else {
			fmt.Fprintf(w, "Tokens are an estimate: %s.\n", out.Numbers.Ledger.CompactorEstimate)
		}
		fmt.Fprintln(w)
		printNextStepsText(w, out)
		printShortLimitDraw(w, out.LimitDraw, false)
		fmt.Fprintf(w, "\n%s\n", fullReportHint)
		return
	}
	fmt.Fprintf(w, "# Downshift report (%s)\n\n", scope)
	if line := out.Headline.Line(); line != "" {
		fmt.Fprintf(w, "**%s**\n\n", line)
	}
	fmt.Fprintf(w, "_%s_\n\n", reportBuildLine(out.Version, out.Commit))
	printReportHead(w, out)
	if len(reportHeadLines(out)) == 0 {
		fmt.Fprintf(w, "%s\n\n", noReportData)
	}
	printNextStepsMarkdown(w, out)
	printSummaryMarkdown(w, out.Summary, out.Numbers.Ledger.CompactorEstimate)
	printShortLimitDraw(w, out.LimitDraw, true)
	fmt.Fprintf(w, "_%s_\n", fullReportHint)
}
