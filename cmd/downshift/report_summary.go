// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"io"
	"sort"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// paneRow is one harness at the head of the report: the figures the
// agents pane shows for a session (tokens saved, share of raw output cut,
// runs, hook against direct calls, spawn verdicts, share of subagent tokens
// on a cheaper model), here for the report's window and every session. Per
// harness, never summed; Compactor and routing tokens are never added.
type paneRow struct {
	Harness        string  `json:"harness"`
	TokensSaved    int64   `json:"compactor_tokens_saved"`
	RawBytes       int64   `json:"compactor_raw_bytes"`
	SavedBytes     int64   `json:"compactor_saved_bytes"`
	CutPct         float64 `json:"compactor_cut_pct"`
	Commands       int64   `json:"compactor_commands"`
	Compacted      int64   `json:"compactor_compacted"`
	RetrievedBytes int64   `json:"compactor_retrieved_bytes"`
	RetrievedPct   float64 `json:"compactor_retrieved_pct,omitempty"`
	// AddedBytes and AddedTokens are the text Downshift put in the model's
	// context (notes, nudge, session-start line); SavedBytes and TokensSaved are
	// already net of them.
	AddedBytes  int64            `json:"compactor_added_bytes,omitempty"`
	AddedTokens int64            `json:"compactor_added_tokens,omitempty"`
	AddedByKind map[string]int64 `json:"compactor_added_by_kind,omitempty"`
	// Honor is how many post-run rows the harness's transcript shows the model
	// received; NotHonoredBytes is the cut of the not-found ones, already left
	// out of SavedBytes. A harness with no transcript shows them unverified.
	Honor           *execwrap.HonorCounts `json:"honor,omitempty"`
	NotHonoredBytes int64                 `json:"compactor_not_honored_bytes,omitempty"`
	// UnverifiedBytes is the cut of the unverified rows, also left out of
	// SavedBytes and shown apart.
	UnverifiedBytes int64 `json:"compactor_unverified_bytes,omitempty"`
	// SavedBytes and CutPct are measured against what the harness shows by
	// default (BaselineBytes); the uncapped figures sit beside them, and
	// Baseline is the phrase that names the limit.
	BaselineBytes      int64  `json:"compactor_baseline_bytes,omitempty"`
	RawCutBytes        int64  `json:"compactor_raw_cut_bytes,omitempty"`
	UncappedSavedBytes int64  `json:"compactor_uncapped_saved_bytes,omitempty"`
	CappedRuns         int64  `json:"compactor_capped_runs,omitempty"`
	OverBaselineRuns   int64  `json:"compactor_over_baseline_runs,omitempty"`
	OverBaselineBytes  int64  `json:"compactor_over_baseline_bytes,omitempty"`
	Baseline           string `json:"compactor_baseline,omitempty"`
	// HookCommands ran through the harness hook (session-tagged);
	// DirectCommands ran with no session (a typed `downshift compact`).
	HookCommands   int64 `json:"compactor_hook_commands"`
	DirectCommands int64 `json:"compactor_direct_commands"`
	ModelSwitched  int   `json:"spawns_model_switched"`
	EffortChanged  int   `json:"spawns_effort_changed"`
	Held           int   `json:"spawns_held"`
	HeldGuardrail  int   `json:"spawns_held_guardrail"`
	// CheaperPct is the share of subagent billable tokens that ran below the
	// session model; meaningful only when CheaperObserved.
	CheaperObserved bool    `json:"cheaper_observed"`
	CheaperPct      float64 `json:"cheaper_pct"`
}

// buildPaneRows computes each harness with events in scope from its own
// events only, through the same accounting.Compute every surface uses.
// Direct runs are one row of their own (accounting.DirectHarness), never inside
// a harness's figures.
func buildPaneRows(events []telemetry.Event, execEvents []execwrap.Event, scope accounting.Scope) []paneRow {
	byHarness := accounting.ByHarness(events, execEvents, scope)
	names := make([]string, 0, len(byHarness))
	for h := range byHarness {
		names = append(names, h)
	}
	sort.Strings(names)
	out := []paneRow{}
	for _, h := range names {
		if s, ok := paneRowOf(h, byHarness[h]); ok {
			out = append(out, s)
		}
	}
	return out
}

// paneRowOf reports false for a harness with nothing in the window. The
// direct row carries the direct runs (Numbers.Direct); every other row its
// hook-routed runs.
func paneRowOf(h string, n accounting.Numbers) (paneRow, bool) {
	c, hook, direct := n.Compactor, n.Compactor.Commands, int64(0)
	if h == accounting.DirectHarness {
		c, hook, direct = n.Direct, 0, n.Direct.Commands
	}
	s := paneRow{
		Harness: h, TokensSaved: c.Tokens, RawBytes: c.RawBytes, SavedBytes: c.SavedBytes,
		Commands: c.Commands, Compacted: c.Compacted, RetrievedBytes: c.RetrievedBytes, RetrievedPct: c.RetrievedPct,
		AddedBytes: c.AddedBytes, AddedTokens: c.AddedTokens, AddedByKind: c.AddedByKind, Honor: c.Honor, NotHonoredBytes: c.NotHonoredBytes, UnverifiedBytes: c.UnverifiedBytes,
		HookCommands: hook, DirectCommands: direct,
		BaselineBytes: c.BaselineBytes, RawCutBytes: c.RawCutBytes, UncappedSavedBytes: c.UncappedSavedBytes, CappedRuns: c.CappedRuns,
		OverBaselineRuns: c.OverBaselineRuns, OverBaselineBytes: c.OverBaselineBytes, Baseline: accounting.BaselineText(c),
		ModelSwitched: n.ModelSwitched, EffortChanged: n.EffortChanged, Held: n.Held, HeldGuardrail: n.HeldGuardrail,
	}
	if shown := c.ShownBytes(); shown > 0 {
		s.CutPct = 100 * float64(c.SavedBytes) / float64(shown)
	}
	if r, ok := n.Routing.ByHarness[h]; ok && r.Spawns > 0 && r.Billable > 0 {
		s.CheaperObserved, s.CheaperPct = true, 100*float64(r.BelowBillable)/float64(r.Billable)
	}
	spawns := s.ModelSwitched + s.EffortChanged + s.Held
	return s, c.Commands > 0 || spawns > 0 || s.CheaperObserved || c.Tokens != 0
}

// shownBytes is the base of the cut share: what the harness would have shown
// by default, or the raw output when no baseline was computed.
func (s paneRow) shownBytes() int64 {
	return accounting.Compactor{RawBytes: s.RawBytes, BaselineTotals: execwrap.BaselineTotals{BaselineBytes: s.BaselineBytes}}.ShownBytes()
}

// paneCells is one harness's row, shared by the markdown and text report.
func paneCells(s paneRow) []string {
	cut := "-"
	if shown := s.shownBytes(); shown > 0 {
		cut = fmt.Sprintf("%.0f%% (%s of %s)", s.CutPct, humanBytes(s.SavedBytes), humanBytes(shown))
	}
	cheaper := "unobserved"
	if s.CheaperObserved {
		cheaper = fmt.Sprintf("%.0f%%", s.CheaperPct)
	}
	read := "-"
	if s.RetrievedBytes > 0 {
		read = humanBytes(s.RetrievedBytes)
		if s.RetrievedPct > 0 {
			read = fmt.Sprintf("%s (%.1f%% of cut)", read, s.RetrievedPct)
		}
	}
	name := s.Harness
	if name == accounting.UnknownHarness {
		name = "unknown (direct/MCP)"
	}
	return []string{
		name, readout.ShortTokens(s.TokensSaved), cut,
		fmt.Sprintf("%d · %d", s.Commands, s.Compacted), fmt.Sprintf("%d · %d", s.HookCommands, s.DirectCommands), read,
		fmt.Sprintf("%d · %d · %d (%d guardrail)", s.ModelSwitched, s.EffortChanged, s.Held, s.HeldGuardrail), cheaper,
	}
}

var paneHeader = []string{
	"harness", "tokens saved", "output cut", "runs · compacted", "hook · direct", "read back",
	"subagents: model · effort · held", "subagent tokens on a cheaper model",
}

// summaryNote says what the table covers and what it never does; estimate
// is the ratio label (tokencalib.Calibration.Label).
func summaryNote(estimate string) string {
	return "One row per harness; the figures below (COMPACTOR, Net, `stats`, `tokens_saved_estimate`) add every row, direct runs included. The direct row holds every run typed or scripted outside a hook, whichever harness it ran in (Claude Code's too): harness rows count hook runs only. Tokens saved are the Compactor's (" + estimate + ", " +
		"net of what `retrieve` read back and of the context Downshift added). Post-run cuts count only once the transcript shows the model got them (the check line below). Cheaper-model tokens still ran, below the session model: never added to tokens saved."
}

func printSummaryMarkdown(w io.Writer, rows []paneRow, estimate string) {
	fmt.Fprint(w, "## Compaction savings per harness\n\nTokens kept out of the context by the Compactor, with the run, read-back and subagent figures, per harness.\n\n")
	if len(rows) == 0 {
		fmt.Fprintf(w, "No compaction events in this window.\n\n%s\n", noEventsLine(nil))
		return
	}
	fmt.Fprint(w, "|")
	for _, h := range paneHeader {
		fmt.Fprintf(w, " %s |", h)
	}
	fmt.Fprint(w, "\n|---|--:|--:|--:|--:|--:|--:|--:|\n")
	for _, s := range rows {
		fmt.Fprint(w, "|")
		for _, c := range paneCells(s) {
			fmt.Fprintf(w, " %s |", c)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "\n_%s_\n\n%s\n", summaryNote(estimate), noEventsLine(paneNames(rows)))
}

// paneNames is the set of harnesses with a row, for the no-events line.
func paneNames(rows []paneRow) map[string]bool {
	have := map[string]bool{}
	for _, r := range rows {
		have[r.Harness] = true
	}
	return have
}

func printSummaryText(w io.Writer, rows []paneRow, scope accounting.Scope) {
	fmt.Fprintf(w, "COMPACTION SAVINGS PER HARNESS (%s; tokens kept out of the context, one row per harness; the COMPACTOR line below adds every row, direct runs included)\n", scope.Label())
	if len(rows) == 0 {
		fmt.Fprintln(w, "   No compaction events in this window.")
		if rest := harnessesWithoutEvents(nil); len(rest) > 0 {
			fmt.Fprintf(w, "   no hook events: %s\n", strings.Join(rest, ", "))
		}
		fmt.Fprintln(w)
		return
	}
	for _, s := range rows {
		cells := paneCells(s)
		fmt.Fprintf(w, "   %-14s %s tokens saved\n", cells[0], cells[1])
		for i := 2; i < len(cells); i++ {
			fmt.Fprintf(w, "      %-36s %s\n", paneHeader[i], cells[i])
		}
		if s.AddedBytes > 0 {
			fmt.Fprintf(w, "      %-36s %s (~%s tokens, already subtracted)\n", "added context", humanBytes(s.AddedBytes)+accounting.AddedKindsText(s.AddedByKind), readout.ShortTokens(s.AddedTokens))
		}
		if line := accounting.HonorText(accounting.Compactor{Honor: s.Honor, NotHonoredBytes: s.NotHonoredBytes, UnverifiedBytes: s.UnverifiedBytes}); line != "" {
			fmt.Fprintf(w, "      %s\n", line)
		}
		if s.Baseline != "" {
			fmt.Fprintf(w, "      %s\n", s.Baseline)
		}
	}
	fmt.Fprintf(w, "   %s\n", summaryNote(scope.Calibration.Label()))
	if rest := harnessesWithoutEvents(paneNames(rows)); len(rest) > 0 {
		fmt.Fprintf(w, "   no hook events: %s\n", strings.Join(rest, ", "))
	}
	fmt.Fprintln(w)
}

// printAddedNotes prints the added-context coverage lines of the data-quality
// block under the summary (format has one %s and the line break), the same
// words stats and report --json carry.
func printAddedNotes(w io.Writer, q accounting.DataQuality, format string) {
	for _, n := range q.AddedNotes() {
		fmt.Fprintf(w, format, n)
	}
}
