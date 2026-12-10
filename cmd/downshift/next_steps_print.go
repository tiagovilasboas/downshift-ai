// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

const (
	nextStepsEmpty   = "Nothing to suggest: no step applies to the data in this window."
	nextStepsPartial = "Some logs were read only in part before the time budget ran out, so this list may be incomplete."
)

// nextStepLine is one numbered step: the sentence, its gain in parentheses
// (unit, basis, evidence) and the command in backticks when one is verified.
func nextStepLine(i int, s accounting.NextStep) string {
	gain := s.Gain
	if s.Evidence != "" {
		gain += "; evidence: " + s.Evidence
	}
	line := fmt.Sprintf("%d. %s (%s)", i+1, s.Title, gain)
	if s.Command != "" {
		return line + ": `" + s.Command + "`"
	}
	return line + "."
}

// nextStepsLines is the block's body: the steps, or the empty-state line, and
// the partial note when a source was read only in part.
func nextStepsLines(steps []accounting.NextStep, partial bool) []string {
	var lines []string
	for i, s := range steps {
		lines = append(lines, nextStepLine(i, s))
	}
	if len(lines) == 0 {
		lines = append(lines, nextStepsEmpty)
	}
	if partial {
		lines = append(lines, nextStepsPartial)
	}
	return lines
}

// printNextStepsMarkdown is the report's block, right after the Summary.
func printNextStepsMarkdown(w io.Writer, out reportOut) {
	fmt.Fprint(w, "## Next steps\n\n")
	for _, l := range nextStepsLines(out.NextSteps, out.NextStepsPartial) {
		fmt.Fprintln(w, l)
	}
	fmt.Fprintln(w)
}

// printNextStepsText is the same block for `report --text`.
func printNextStepsText(w io.Writer, out reportOut) {
	fmt.Fprint(w, "NEXT STEPS (the actions that would save the most here)\n")
	for _, l := range nextStepsLines(out.NextSteps, out.NextStepsPartial) {
		fmt.Fprintf(w, "   %s\n", l)
	}
	fmt.Fprintln(w)
}

// printSessionNextSteps writes the block under the session tree, from the
// events the tree already read plus the skip and main-work logs. The tool and
// MCP steps need the transcript read and stay in `downshift report`.
func printSessionNextSteps(w io.Writer, events []telemetry.Event) {
	plan := sessionNextSteps(events, time.Now())
	fmt.Fprintf(w, "\nNext steps (last %d days; `downshift report` adds the tool and MCP steps)\n", defaultReportDays)
	for _, l := range nextStepsLines(plan.Steps, plan.Partial) {
		fmt.Fprintf(w, "  %s\n", l)
	}
}
