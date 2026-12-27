// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

// statsRow is one line of the short stats: a label, its figure, and what the
// figure is a share of.
type statsRow struct{ label, value, note string }

// printStatsShort writes the default stats: one figure per line, the notes that
// say how far to trust them, and where the rest is. Every figure is one
// --detail also prints; tokens saved and tokens that ran on a lighter model
// stay on separate lines and are never added.
func printStatsShort(w io.Writer, nums accounting.Numbers, events []telemetry.Event, q accounting.DataQuality) {
	width := terminalWidth(w)
	fmt.Fprintf(w, "Downshift · %s\n\n", nums.Scope.Label())
	rows := append(statsCompactorRows(nums), statsRoutingRows(events)...)
	writeStatsRows(w, rows, width)

	if n := readout.Aggregate(events).FrontierOnDoubt; n > 0 {
		fmt.Fprintf(w, "\n  ! %d subagents moved to the heaviest model on a doubtful decision: downshift stats --detail\n", n)
	}

	added := q.AddedNotes()
	for _, n := range q.Lines() {
		if slices.Contains(added, n) {
			continue // when each cost began to be logged: detail, not a warning
		}
		fmt.Fprintln(w)
		for i, line := range wrapWords(n, max(width-4, minFitWidth)) {
			fmt.Fprintf(w, "%s%s\n", map[bool]string{true: "  ! ", false: "    "}[i == 0], line)
		}
	}
	fmt.Fprintf(w, "\nTokens are an estimate, not an invoice.\nmore: downshift stats --detail · downshift report\n")
}

func statsCompactorRows(nums accounting.Numbers) []statsRow {
	c := nums.Compactor
	if c.Commands == 0 {
		return nil
	}
	note := ""
	if shown := c.ShownBytes(); shown > 0 {
		note = fmt.Sprintf("%.0f%% of command output cut (%s of %s)", 100*float64(c.SavedBytes)/float64(shown), humanBytes(c.SavedBytes), humanBytes(shown))
	}
	return []statsRow{
		{"Tokens saved", readout.ShortTokens(c.Tokens), note},
		{"Commands", fmt.Sprint(c.Commands), fmt.Sprintf("%d compacted", c.Compacted)},
	}
}

func statsRoutingRows(events []telemetry.Event) []statsRow {
	total := readout.Aggregate(events).Total
	if total == 0 {
		return nil
	}
	rows := []statsRow{{"Subagents", fmt.Sprint(total), ""}}
	v := readout.RoutingTokens(events)
	for _, h := range v.HarnessOrder() {
		r := v.ByHarness[h]
		if !r.Observed() || r.Billable <= 0 {
			continue
		}
		rows = append(rows, statsRow{"Lighter model", fmt.Sprintf("%.0f%%", r.BelowShare()),
			fmt.Sprintf("%s: %s of %s subagent tokens", h, readout.ShortTokens(r.BelowBillable), readout.ShortTokens(r.Billable))})
		if short := v.QuotaByHarness[h].Short(); short != "" {
			share, rest, _ := strings.Cut(short, " ")
			dir, _, _ := strings.Cut(rest, " (")
			rows = append(rows, statsRow{"Quota estimate", share, fmt.Sprintf("%s: %s than on the session model", h, dir)})
		}
	}
	return rows
}

// writeStatsRows aligns the three columns. A note that does not fit continues
// under itself.
func writeStatsRows(w io.Writer, rows []statsRow, width int) {
	label, value := 0, 0
	for _, r := range rows {
		label, value = max(label, utf8.RuneCountInString(r.label)), max(value, utf8.RuneCountInString(r.value))
	}
	for _, r := range rows {
		lead := fmt.Sprintf("  %-*s  %*s  ", label, r.label, value, r.value)
		if r.note == "" {
			fmt.Fprintln(w, strings.TrimRight(lead, " "))
			continue
		}
		pad := strings.Repeat(" ", utf8.RuneCountInString(lead))
		for i, line := range wrapWords(r.note, max(width-len(pad), minFitWidth)) {
			if i > 0 {
				lead = pad
			}
			fmt.Fprintf(w, "%s%s\n", lead, line)
		}
	}
}
