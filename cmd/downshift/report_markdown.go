// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"io"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
)

// printReportMarkdown writes the report of --full: the sections of the text
// report, from the same reportOut the --json output encodes, as headings and
// tables a chat renders. Per harness, never summed; no money.
func printReportMarkdown(w io.Writer, out reportOut, scope string) {
	fmt.Fprintf(w, "# Downshift report (%s)\n\n", scope)
	if line := out.Headline.Line(); line != "" {
		fmt.Fprintf(w, "**%s**\n\n", line)
	}
	fmt.Fprintf(w, "_%s_\n\n", reportBuildLine(out.Version, out.Commit))
	printReportHead(w, out)
	printNextStepsMarkdown(w, out)
	printSummaryMarkdown(w, out.Summary, out.Numbers.Ledger.CompactorEstimate)
	printAddedNotes(w, out.DataQuality, "_%s_\n\n")
	if n := out.Numbers.Compactor.RetrievedBytes; n > 0 {
		fmt.Fprintf(w, "_Read back with `retrieve`: %d bytes; the charged part is subtracted from the savings above%s._\n\n", n, accounting.ReadBackApartText(out.Numbers.Compactor))
	}
	for _, s := range out.Summary {
		if line := accounting.HonorText(accounting.Compactor{Honor: s.Honor, NotHonoredBytes: s.NotHonoredBytes, UnverifiedBytes: s.UnverifiedBytes}); line != "" {
			fmt.Fprintf(w, "_%s: %s_\n\n", s.Harness, line)
		}
		if s.Baseline != "" {
			fmt.Fprintf(w, "_%s: %s._\n\n", s.Harness, s.Baseline)
		}
	}
	if n := out.Numbers.Compactor.AddedBytes; n > 0 {
		c := out.Numbers.Compactor
		fmt.Fprintf(w, "_Added context: %d bytes%s (~%s tokens) Downshift put in the model's context, already subtracted._\n\n",
			n, accounting.AddedKindsText(c.AddedByKind), readout.ShortTokens(c.AddedTokens))
	}
	if line := accounting.NetArithmeticText(out.Numbers.Compactor); line != "" {
		fmt.Fprintf(w, "_Net: %s._\n\n", line)
	}
	for _, e := range out.ToolDeny {
		fmt.Fprintf(w, "_%s._\n\n", toolDenyText(e))
	}
	printOwnContextMarkdown(w, out)
	fmt.Fprintln(w)
	printCompactionDetailMarkdown(w, out.CompactionDetail)
	readout.PrintRoutingSectionMarkdown(w, out.Report.Routing)
	printEfficiencyMarkdown(w, out.Efficiency)

	readout.PrintSegmentedReportMarkdown(w, out.Report, out.ByHarness)
	printOutcomeOriginMarkdown(w, out.Report.OutcomeMatrix)

	fmt.Fprint(w, "## Why spawns changed\n\n")
	if out.WhySpawnsChanged.Decisions == 0 {
		fmt.Fprint(w, "No routing events in this window.\n\n")
	} else {
		fmt.Fprintln(w, "| harness | spawns | by verdict | top reasons |")
		fmt.Fprintln(w, "|---|--:|---|---|")
		for _, h := range out.WhySpawnsChanged.Harnesses {
			fmt.Fprintf(w, "| %s | %d | %s | %s |\n", h.Harness, h.Decisions, joinCounts(h.ByVerdict), joinReasons(h.TopReasons))
		}
		fmt.Fprintln(w)
	}

	fmt.Fprint(w, "## Main session mechanical work\n\nRead, search and shell calls a small-tier subagent could take.\n\n")
	fmt.Fprintln(w, "| harness | calls |")
	fmt.Fprintln(w, "|---|---|")
	for _, r := range out.MainSessionWork {
		fmt.Fprintf(w, "| %s | %s |\n", r.Harness, mainWorkText(r))
	}

	fmt.Fprint(w, "\n## Quota used per harness\n\n")
	fmt.Fprintln(w, "| harness | 5h · week |")
	fmt.Fprintln(w, "|---|---|")
	for _, r := range out.TokensByHarness {
		fmt.Fprintf(w, "| %s | %s |\n", r.Harness, quotaText(r.Quota))
	}
	printLimitDraw(w, out.LimitDraw, true)
	fmt.Fprintf(w, "\n## Planner and workers\n\n%s\n", accounting.AdoptionLine(out.Adoption))
}

// noEventsLine names the known harnesses with no hook event in the window
// (they may still have direct or skip rows).
func noEventsLine(have map[string]bool) string {
	rest := harnessesWithoutEvents(have)
	if len(rest) == 0 {
		return ""
	}
	return "_No hook events: " + strings.Join(rest, ", ") + "._\n"
}
