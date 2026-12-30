// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"io"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
)

// detailFamilies is how many families a harness shows; --json carries all.
const detailFamilies = 8

// notCompactedLabel words a passthrough reason code for people.
var notCompactedLabel = map[string]string{
	"unrecognized_output": "output shape not recognized",
	"small_output":        "output already short",
	"no_retrieve":         "agent has no tool to read a cut back",
	"nonzero_exit":        "command failed, output kept whole",
	"refused":             "not allowlisted, did not run",
	"too_large":           "over the hold limit, raw output not kept",
	"stderr_output":       "stderr with a terminal on stdin, streamed",
	"hold_timeout":        "held past the hold bound, streamed",
	"not_recorded":        "reason not recorded",
	"retrieve":            "retrieved output or Downshift's own answer, kept whole",
}

// skippedLabel words a skip reason code for people.
var skippedLabel = map[string]string{
	"metachar":        "pipe, list, quote or redirect",
	"too_long":        "command too long",
	"already_wrapped": "already wrapped",
	"not_allowlisted": "family not allowlisted",
	"denied":          "a deny or ask rule covers it",
	"disabled":        "Compactor off or nested",
	"abs_path":        "binary given by absolute path",
	"empty":           "empty command",
	"advised":         "advice added, command blocked until re-run wrapped",
	"reviewed_input":  "auto mode, output left to the post-run cut",
}

// detailLabel words a passthrough_detail code for people.
var detailLabel = map[string]string{
	"danger_word":      "failure or secret word in the output",
	"ansi":             "terminal escape in the output",
	"cr":               "carriage return (progress redraw)",
	"no_final_newline": "output has no final newline",
	"unknown_shape":    "no known line shape",
	"no_compressor":    "family has no compressor",
	"table":            "table shown whole",
	"compressor_panic": "compressor failed, output kept",
	"anti_loop_bypass": "repeated failure in session; raw output kept to break loop",
}

// metacharLabel words a metachar class for people.
var metacharLabel = map[string]string{
	"semicolon": "; command list", "and": "&& chain", "or": "|| chain", "pipe": "| pipe",
	"background": "& background", "subst": "$ substitution", "backtick": "backtick substitution",
	"redirect": "redirect", "quote": "quote", "newline": "newline", "glob": "glob or brace",
	"backslash": "backslash", "paren": "parenthesis", "other": "other character",
}

var unknownLabel = map[string]string{
	"no_harness_env":  "compact run outside any hook",
	"post_tool_use":   "post-run hook, harness not resolved",
	"hook_no_harness": "pre-run hook, harness not resolved",
	"legacy_row":      "row written before the entry field",
	"skip_row":        "hook skip row (no entry recorded)",
}

func reasonLabel(labels map[string]string, code string) string {
	if l, ok := labels[code]; ok {
		return l
	}
	return code
}

// printCompactionDetailMarkdown writes, per harness, the families, why runs
// were not compacted and why the hook left commands unwrapped.
func printCompactionDetailMarkdown(w io.Writer, d accounting.CompactionDetail) {
	for _, h := range d.Harnesses {
		fmt.Fprintf(w, "### %s: %d commands, %d compacted\n\n", h.Harness, h.Commands, h.Compacted)
		if len(h.Families) > 0 {
			fmt.Fprintf(w, "**By family** (largest output first; %s; avoided is gross: before read-back, added context, bytes over the default and cuts not found or unverified)\n\n", detailBasis(d))
			fmt.Fprintln(w, "| family | commands | compacted | output tokens | tokens avoided | cut |")
			fmt.Fprintln(w, "|---|--:|--:|--:|--:|--:|")
			for _, f := range firstFamilies(h.Families) {
				fmt.Fprintf(w, "| %s | %d | %d | %s | %s | %s |\n", f.Family, f.Commands, f.Compacted,
					readout.ShortTokens(f.RawTokens), readout.ShortTokens(f.AvoidedTokens), cutPct(f))
			}
			if more := len(h.Families) - detailFamilies; more > 0 {
				fmt.Fprintf(w, "\n_%d more families in `--json`._\n", more)
			}
			fmt.Fprintln(w)
		}
		printOtherMarkdown(w, h.Other)
		if line := changedRereadsText(h.ChangedRereads); line != "" {
			fmt.Fprintf(w, "_%s._\n\n", line)
		}
		reasonTableMarkdown(w, "**Not compacted**", "commands", h.NotCompacted, notCompactedLabel)
		reasonTableMarkdown(w, "**Ran no program** (not counted as commands)", "rows", h.NotRuns, notCompactedLabel)
		reasonTableMarkdown(w, "**Left unwrapped by the hook**", "calls", h.Skipped, skippedLabel)
		reasonTableMarkdown(w, "**Not compacted, detail** (output shape not recognized)", "commands", h.PassthroughDetails, detailLabel)
		reasonTableMarkdown(w, "**Left unwrapped, metacharacter**", "calls", h.SkipMetachars, metacharLabel)
		reasonTableMarkdown(w, "**Why the harness is unknown**", "rows", h.UnknownReasons, unknownLabel)
	}
}

func reasonTableMarkdown(w io.Writer, title, unit string, rs []accounting.ReasonCount, labels map[string]string) {
	if len(rs) == 0 {
		return
	}
	fmt.Fprintf(w, "%s\n\n| reason | %s |\n|---|--:|\n", title, unit)
	for _, r := range rs {
		fmt.Fprintf(w, "| %s | %d |\n", reasonLabel(labels, r.Reason), r.Count)
	}
	fmt.Fprintln(w)
}

// changedRereadsText is the one line on reads of changed files, "" for none.
func changedRereadsText(c *accounting.ChangedRereads) string {
	if c == nil {
		return ""
	}
	return fmt.Sprintf("Changed-file re-reads (observed only): %d, %d bytes (measured); %d with a diff: %d bytes read, ~%d as a diff (estimated); %d diff unknown",
		c.Reads, c.Bytes, c.DiffReads, c.DiffReadBytes, c.DiffBytes, c.Unknown())
}

// printCompactionDetailText is the same detail for the plain-text report.
func printCompactionDetailText(w io.Writer, d accounting.CompactionDetail) {
	if len(d.Harnesses) == 0 {
		return
	}
	fmt.Fprintf(w, "\nCOMPACTION DETAIL PER HARNESS (%s; avoided is gross: before read-back, added context, bytes over the default and cuts not found or unverified)\n", detailBasis(d))
	for _, h := range d.Harnesses {
		fmt.Fprintf(w, "   %s: %d commands, %d compacted\n", h.Harness, h.Commands, h.Compacted)
		if len(h.Families) > 0 {
			fmt.Fprintf(w, "      %-18s %8s %9s %13s %14s %5s\n", "family", "commands", "compacted", "output tokens", "tokens avoided", "cut")
			for _, f := range firstFamilies(h.Families) {
				fmt.Fprintf(w, "      %-18s %8d %9d %13s %14s %5s\n", f.Family, f.Commands, f.Compacted,
					readout.ShortTokens(f.RawTokens), readout.ShortTokens(f.AvoidedTokens), cutPct(f))
			}
			if more := len(h.Families) - detailFamilies; more > 0 {
				fmt.Fprintf(w, "      %d more families in --json\n", more)
			}
		}
		printOtherText(w, h.Other)
		if line := changedRereadsText(h.ChangedRereads); line != "" {
			fmt.Fprintf(w, "      %s\n", line)
		}
		reasonLinesText(w, "not compacted", h.NotCompacted, notCompactedLabel)
		reasonLinesText(w, "ran no program (not counted as commands)", h.NotRuns, notCompactedLabel)
		reasonLinesText(w, "left unwrapped by the hook", h.Skipped, skippedLabel)
		reasonLinesText(w, "not compacted, detail", h.PassthroughDetails, detailLabel)
		reasonLinesText(w, "left unwrapped, metacharacter", h.SkipMetachars, metacharLabel)
		reasonLinesText(w, "why the harness is unknown", h.UnknownReasons, unknownLabel)
	}
}

func reasonLinesText(w io.Writer, title string, rs []accounting.ReasonCount, labels map[string]string) {
	if len(rs) == 0 {
		return
	}
	fmt.Fprintf(w, "      %s:\n", title)
	for _, r := range rs {
		fmt.Fprintf(w, "         %-34s %d\n", reasonLabel(labels, r.Reason), r.Count)
	}
}

func firstFamilies(fs []accounting.FamilyCompaction) []accounting.FamilyCompaction {
	if len(fs) > detailFamilies {
		return fs[:detailFamilies]
	}
	return fs
}

// cutPct is the share of what the harness would have shown of a family's
// output that the Compactor kept out, or "-" when no output was measured. Uses the same byte basis as report_summary.go
// so /4 token truncation does not skew small families.
func cutPct(f accounting.FamilyCompaction) string {
	if f.BaselineBytes > 0 {
		return fmt.Sprintf("%.0f%%", 100*float64(f.CutBytes)/float64(f.BaselineBytes))
	}
	if f.RawBytes > 0 {
		return fmt.Sprintf("%.0f%%", 100*float64(f.CutBytes)/float64(f.RawBytes))
	}
	if f.RawTokens <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(f.AvoidedTokens)/float64(f.RawTokens))
}

// detailBasis words the token ratio behind the detail figures: the calibrated
// bytes per token measured on the user's sessions, or the fixed fallback.
func detailBasis(d accounting.CompactionDetail) string {
	if d.Basis == "" {
		return "tokens are an estimate"
	}
	return "tokens are an estimate, " + d.Basis
}
