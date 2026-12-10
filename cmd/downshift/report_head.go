// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

// headTopFamilies is how many command families the summary names.
const headTopFamilies = 3

// printReportHead writes the short summary under the title; nothing when the
// report has nothing to summarize.
func printReportHead(w io.Writer, out reportOut) {
	lines := reportHeadLines(out)
	if len(lines) == 0 {
		return
	}
	fmt.Fprint(w, "## Summary\n\n")
	for _, l := range lines {
		fmt.Fprintf(w, "- %s\n", l)
	}
	fmt.Fprintln(w)
}

// reportHeadLines is the short summary at the top of the markdown report: one
// fact per bullet, from figures the report already computed. A bullet whose
// data is absent is skipped; with nothing to say it returns nil, so a fresh
// install prints no section. Compactor tokens and tokens that ran on a lighter
// model are on separate lines and never added; tokens only, no money.
func reportHeadLines(out reportOut) []string {
	var lines []string
	lines = append(lines, headCompactor(out)...)
	lines = append(lines, headFamilies(out)...)
	lines = append(lines, headRouting(out)...)
	lines = append(lines, headQuota(out)...)
	lines = append(lines, headEfficiency(out)...)
	if len(lines) == 0 {
		return nil
	}
	return append(lines, "Details below: per harness, per family, routing, efficiency, rework, quota.")
}

func headCompactor(out reportOut) []string {
	c := out.Numbers.Compactor
	if c.Commands == 0 {
		return nil
	}
	cut := "output cut unobserved"
	if shown := c.ShownBytes(); shown > 0 {
		cut = fmt.Sprintf("%.0f%% of what the harnesses show by default cut (%s of %s)", 100*float64(c.SavedBytes)/float64(shown), humanBytes(c.SavedBytes), humanBytes(shown))
	}
	line := fmt.Sprintf("Compactor, across harnesses: %s tokens saved, %s; %d runs, %d compacted.",
		readout.ShortTokens(c.Tokens), cut, c.Commands, c.Compacted)
	if b := accounting.BaselineText(c); b != "" {
		line += " " + strings.ToUpper(b[:1]) + b[1:] + "."
	}
	return []string{line}
}

// headFamilies names the families that avoided the most tokens, summed over
// harnesses. These are gross figures from the per-family rows (before read-back
// and unproven post-run cuts are subtracted), hook runs only, so they do not add
// up to the net headline above.
func headFamilies(out reportOut) []string {
	sum := map[string]int64{}
	for _, h := range out.CompactionDetail.Harnesses {
		if h.Harness == accounting.DirectHarness {
			continue
		}
		for _, f := range h.Families {
			if f.AvoidedTokens > 0 {
				sum[f.Family] += f.AvoidedTokens
			}
		}
	}
	names := make([]string, 0, len(sum))
	for n := range sum {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if sum[names[i]] != sum[names[j]] {
			return sum[names[i]] > sum[names[j]]
		}
		return names[i] < names[j]
	})
	if len(names) > headTopFamilies {
		names = names[:headTopFamilies]
	}
	if len(names) == 0 {
		return nil
	}
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = fmt.Sprintf("%s %s", n, readout.ShortTokens(sum[n]))
	}
	return []string{"Top command families by gross tokens avoided (before read-back and unverified cuts, hook runs only): " + strings.Join(parts, ", ") + "."}
}

func headRouting(out reportOut) []string {
	v := out.Report.Routing
	var shares, moved []string
	for _, h := range v.HarnessOrder() {
		r := v.ByHarness[h]
		if !r.Observed() || r.Billable <= 0 {
			continue
		}
		// The share is of tokens; the agents are a second fact, never its source.
		shares = append(shares, fmt.Sprintf("%s %.0f%% of tokens (%s of %s); %d of %d agents", h, r.BelowShare(),
			readout.ShortTokens(r.BelowBillable), readout.ShortTokens(r.Billable), r.BelowSpawns, r.Spawns))
		if r.RewrittenSpawns > 0 {
			moved = append(moved, fmt.Sprintf("%s %s", h, readout.ShortTokens(r.RewrittenBillable)))
		}
	}
	if len(shares) == 0 {
		return nil
	}
	lines := []string{"Routing, subagent tokens that ran on a lighter model: " + strings.Join(shares, ", ") + "."}
	if len(moved) > 0 {
		lines = append(lines, "Routing, tokens moved by Downshift: "+strings.Join(moved, ", ")+".")
	}
	return lines
}

func headQuota(out reportOut) []string {
	v := out.Report.Routing
	var lines []string
	for _, h := range v.HarnessOrder() {
		if q := v.QuotaByHarness[h].Short(); q != "" {
			lines = append(lines, fmt.Sprintf("Quota estimate, %s: %s than on the session model.", h, q))
		}
	}
	return lines
}

func headEfficiency(out reportOut) []string {
	var lines []string
	for _, h := range out.Efficiency.Harnesses {
		if h.Ended == 0 && !h.PremiumObserved {
			continue
		}
		premium := "unobserved"
		if h.PremiumObserved {
			premium = fmt.Sprintf("%.0f%% (%d of %d)", h.PremiumPreservedPct, h.NonFrontier, h.TierKnown)
		}
		lines = append(lines, fmt.Sprintf("Efficiency, %s: premium preserved %s; completed %s; rework %s.",
			h.Harness, premium, completedText(h), reworkShort(h)))
	}
	return lines
}

func reworkShort(h accounting.HarnessEfficiency) string {
	if h.Ended == 0 {
		return "unobserved"
	}
	return fmt.Sprintf("%.0f%% (%d of %d ended)", h.ReworkRatio*100, h.Reworked, h.Ended)
}
