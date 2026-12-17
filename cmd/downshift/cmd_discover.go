// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/transcriptroots"
	"io"
	"os"
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/missedsavings"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

// runDiscover scans harness transcripts for commands the compactor would have
// changed but that ran bare. It only parses flags and renders; the scan lives
// in internal/missedsavings and never writes what it reads. The home directory is
// resolved here and passed in.
func runDiscover(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("discover", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	since := fs.String("since", "7d", "")
	days := fs.Int("days", 0, "")
	harness := fs.String("harness", missedsavings.HarnessAll, "")
	top := fs.Int("top", 10, "")
	dedup := fs.Bool("dedup", false, "")
	asJSON := fs.Bool("json", false, "")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 || *top < 0 {
		fmt.Fprintln(stderr, "usage: downshift discover [--since 7d | --days 7] [--harness claude-code|codex|all] [--top N] [--dedup] [--json]")
		return 2
	}
	var sinceSet, daysSet bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "since":
			sinceSet = true
		case "days":
			daysSet = true
		}
	})
	if sinceSet && daysSet {
		fmt.Fprintln(stderr, "discover: --days and --since cannot be combined")
		return 2
	}
	var (
		window time.Duration
		label  string
		err    error
	)
	if daysSet {
		if *days <= 0 {
			fmt.Fprintf(stderr, "discover: invalid --days value: %d\n", *days)
			return 2
		}
		window = time.Duration(*days) * 24 * time.Hour
		label = fmt.Sprintf("%dd", *days)
	} else {
		window, err = parseSinceDuration(*since)
		if err != nil {
			fmt.Fprintf(stderr, "discover: %v\n", err)
			return 2
		}
		label = *since
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(stderr, "discover: cannot resolve the home directory: %v\n", err)
		return 1
	}
	rep, err := missedsavings.Scan(missedsavings.Options{Home: home, ClaudeRoots: claudecode.WithRoots(claudecode.TranscriptRoots(home, os.Getenv), transcriptroots.Known(missedsavings.HarnessClaudeCode)), Harness: *harness, Since: window, Label: label, Top: *top, Dedup: *dedup})
	if err != nil {
		fmt.Fprintf(stderr, "discover: %v\n", err)
		return 2
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return 1
		}
		return 0
	}
	renderDiscover(stdout, rep)
	return 0
}

// renderDiscover prints the report as plain text.
func renderDiscover(w io.Writer, r missedsavings.Report) {
	if r.Dedup {
		fmt.Fprintf(w, "Downshift discover: last %s, %d transcript files (dedup by tool_use_id, %d duplicates skipped)\n\n", r.Since, r.Files, r.Total.DuplicatesSkipped)
	} else {
		fmt.Fprintf(w, "Downshift discover: last %s, %d transcript files\n\n", r.Since, r.Files)
	}
	for _, h := range r.Harnesses {
		fmt.Fprintf(w, "%-12s %d commands: %d compacted, %d compactible but bare (%s), %d skipped\n",
			h.Harness, h.Commands, h.Wrapped, h.Bare, humanBytes(h.BareBytes), h.Skipped)
	}
	t := r.Total
	fmt.Fprintf(w, "%-12s %d commands: %d compacted, %d compactible but bare (%s), %d skipped\n",
		"all", t.Commands, t.Wrapped, t.Bare, humanBytes(t.BareBytes), t.Skipped)
	c := t.Coverage
	fmt.Fprintf(w, "\nCoverage (compacted output / total tool output):\n")
	fmt.Fprintf(w, "  %-10s %s / %s (%.1f%%)\n", "bash", humanBytes(c.BashCompactedBytes), humanBytes(c.BashTotalBytes), c.BashCoveragePct)
	fmt.Fprintf(w, "  %-10s %s / %s (%.1f%%)\n", "non-bash", humanBytes(c.NonBashCompactedBytes), humanBytes(c.NonBashTotalBytes), c.NonBashCoveragePct)
	fmt.Fprintf(w, "  %-10s %s / %s (%.1f%%)\n", "total", humanBytes(c.TotalCompactedBytes), humanBytes(c.TotalOutputBytes), c.TotalCoveragePct)
	renderTurns(w, r)
	renderAdvisor(w, r)
	renderReopen(w, r)
	renderCounts(w, fmt.Sprintf("Skipped by reason (count, uncut output; %s in all):", humanBytes(t.SkippedBytes)), t.SkipReason, t.SkipReasonBytes)
	renderCounts(w, "Metachar skips by kind:", t.MetacharKind, nil)
	renderCounts(w, "Skipped by refusal stage (count, uncut output):", t.SkipStage, t.SkipStageBytes)
	if len(r.Top) == 0 {
		fmt.Fprintln(w, "\nNo bare compactible commands found.")
		return
	}
	fmt.Fprintln(w, "\nTop missed (family, command, count, result size):")
	for i, m := range r.Top {
		fmt.Fprintf(w, "  %2d. %-22s %-12s %5d  %s\n", i+1, m.Family, m.Binary, m.Count, humanBytes(m.Bytes))
	}
	fmt.Fprintln(w, "\nRun `downshift enable` or `downshift setup` so these go through the compactor.")
}

// renderTurns prints how the main session's turns that edited code ended.
func renderTurns(w io.Writer, r missedsavings.Report) {
	fmt.Fprintf(w, "\nMain-session turns that edited code (last check after the last edit):\n")
	if r.Total.Turns.Edit == 0 {
		fmt.Fprintf(w, "  no turn edited code (%d turns read)\n", r.Total.Turns.Total)
		return
	}
	for _, h := range r.Harnesses {
		u := h.Turns
		fmt.Fprintf(w, "  %-12s %d of %d turns: %d verified (%.1f%%), %d failed, %d unchecked, %d unknown; lines added per turn p50 %d, p90 %d\n",
			h.Harness, u.Edit, u.Total, u.Verified, u.VerifiedPct, u.Failed, u.Unchecked, u.Unknown, u.LinesP50, u.LinesP90)
	}
}

// renderAdvisor prints the main model's calls to an advisor model (Claude
// Code's /advisor): the provider reports them apart from the message's own
// usage, and each one re-reads the conversation at the advisor's rate.
func renderAdvisor(w io.Writer, r missedsavings.Report) {
	if r.Total.Advisor.Calls == 0 {
		return
	}
	fmt.Fprintf(w, "\nAdvisor calls (each re-reads the conversation, billed at the advisor model's rate):\n")
	for _, h := range r.Harnesses {
		a := h.Advisor
		if a.Calls == 0 {
			continue
		}
		fmt.Fprintf(w, "  %-12s %s: %s input (%s cached), %s output tokens\n", h.Harness, plural(a.Calls, "call"),
			readout.ShortTokens(a.InputTokens+a.CachedTokens), readout.ShortTokens(a.CachedTokens), readout.ShortTokens(a.OutputTokens))
		for _, m := range a.ByModel {
			fmt.Fprintf(w, "    %-24s %s, %s input, %s output\n", m.Model, plural(m.Calls, "call"), readout.ShortTokens(m.InputTokens), readout.ShortTokens(m.OutputTokens))
		}
	}
}

// renderCounts prints a titled count table, largest first, names breaking ties.
// With sizes it orders by size and prints each row's size after its count.
func renderCounts(w io.Writer, title string, counts map[string]int, sizes map[string]int64) {
	if len(counts) == 0 {
		return
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if sizes != nil && sizes[a] != sizes[b] {
			return sizes[a] > sizes[b]
		}
		return counts[a] > counts[b] || counts[a] == counts[b] && a < b
	})
	fmt.Fprintf(w, "\n%s\n", title)
	for _, k := range keys {
		if sizes == nil {
			fmt.Fprintf(w, "  %-18s %d\n", k, counts[k])
			continue
		}
		fmt.Fprintf(w, "  %-18s %6d  %s\n", k, counts[k], humanBytes(sizes[k]))
	}
}
