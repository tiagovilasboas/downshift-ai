// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"io"
)

const outcomeAgentNote = "Observational: agents get different work, so one row does not compare with another. A task with no tier counted is one whose model was not seen."

const outcomeOriginNote = "Observational: origins are not randomized, so this does not show that a cheaper model causes fewer or more failures."

func checkedShareText(o readout.OriginOutcome) string {
	if s, ok := o.CheckedShare(); ok {
		return fmt.Sprintf("%.0f%%", s*100)
	}
	return "-"
}

func originLabel(o readout.OriginOutcome) string {
	if o.SmallSample() {
		return fmt.Sprintf("%s (small sample, n<%d)", o.Origin, readout.SmallSampleN)
	}
	return string(o.Origin)
}

// printOutcomeOriginMarkdown writes accepted vs rework per spawn origin.
func printOutcomeOriginMarkdown(w io.Writer, matrix []readout.OutcomeMatrixRow) {
	rows := readout.OutcomesByOrigin(matrix)
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(w, "## Outcomes by origin (observational)\n\n%s\n\n", outcomeOriginNote)
	fmt.Fprintln(w, "| origin | n | accepted | checked | check failed | reworked + errored | unknown |")
	fmt.Fprintln(w, "|---|--:|--:|--:|--:|--:|--:|")
	for _, o := range rows {
		fmt.Fprintf(w, "| %s | %d | %d | %s | %d | %d | %d |\n", originLabel(o), o.N, o.Accepted(),
			checkedShareText(o), o.Outcomes.CheckFailed, o.ReworkedOrErrored(), o.Outcomes.Unknown)
	}
	fmt.Fprintln(w)
	printOutcomeAgentMarkdown(w, matrix)
}

// printOutcomeOriginText is the same block for the plain-text report.
func printOutcomeOriginText(w io.Writer, matrix []readout.OutcomeMatrixRow) {
	rows := readout.OutcomesByOrigin(matrix)
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(w, "\nOUTCOMES BY ORIGIN (observational)\n   %s\n", outcomeOriginNote)
	for _, o := range rows {
		fmt.Fprintf(w, "   %s: n=%d accepted=%d checked=%s check_failed=%d reworked+errored=%d unknown=%d\n",
			originLabel(o), o.N, o.Accepted(), checkedShareText(o), o.Outcomes.CheckFailed, o.ReworkedOrErrored(), o.Outcomes.Unknown)
	}
	fmt.Fprintf(w, "\nOUTCOMES BY AGENT (observational)\n   %s\n", outcomeAgentNote)
	for _, a := range readout.OutcomesByAgent(matrix) {
		fmt.Fprintf(w, "   %s: n=%d small=%d mid=%d frontier=%d accepted=%d checked=%s check_failed=%d reworked+errored=%d unknown=%d\n",
			agentLabel(a), a.N, a.Small, a.Mid, a.Frontier, a.Accepted(), checkedShareText(a.OriginOutcome), a.Outcomes.CheckFailed, a.ReworkedOrErrored(), a.Outcomes.Unknown)
	}
}

func agentLabel(a readout.AgentOutcome) string {
	if a.SmallSample() {
		return fmt.Sprintf("%s (small sample, n<%d)", a.Agent, readout.SmallSampleN)
	}
	return a.Agent
}

// printOutcomeAgentMarkdown writes, per agent, the tier its tasks ran on and
// how they ended.
func printOutcomeAgentMarkdown(w io.Writer, matrix []readout.OutcomeMatrixRow) {
	fmt.Fprintf(w, "## Outcomes by agent (observational)\n\n%s\n\n", outcomeAgentNote)
	fmt.Fprintln(w, "| agent | n | small | mid | frontier | accepted | checked | check failed | reworked + errored | unknown |")
	fmt.Fprintln(w, "|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|")
	for _, a := range readout.OutcomesByAgent(matrix) {
		fmt.Fprintf(w, "| %s | %d | %d | %d | %d | %d | %s | %d | %d | %d |\n", agentLabel(a), a.N, a.Small, a.Mid, a.Frontier, a.Accepted(),
			checkedShareText(a.OriginOutcome), a.Outcomes.CheckFailed, a.ReworkedOrErrored(), a.Outcomes.Unknown)
	}
	fmt.Fprintln(w)
}
