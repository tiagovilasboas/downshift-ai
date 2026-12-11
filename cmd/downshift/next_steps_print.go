// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

const (
	nextStepsEmpty = "Nothing to suggest: no step applies to the data in this window."
	// nextStepsNotTokens heads the steps that do not save measured tokens.
	nextStepsNotTokens = "Not measured here, or quota rather than tokens:"
	nextStepsPartial   = "Some logs were read only in part before the time budget ran out, so this list may be incomplete."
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

// nextStepsLines is the block's body: the steps (token steps first, the rest
// under their own sub-heading), or the empty-state line, and the partial note
// when a source was read only in part. Numbering runs across both groups.
func nextStepsLines(steps []accounting.NextStep, partial bool) []string {
	var lines []string
	apart := false
	for i, s := range steps {
		if s.Kind != accounting.KindTokens && !apart {
			apart = true
			lines = append(lines, nextStepsNotTokens)
		}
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
	for _, l := range reportNextStepsLines(out) {
		fmt.Fprintln(w, l)
	}
	fmt.Fprintln(w)
	if len(out.FollowedSteps) > 0 {
		fmt.Fprintf(w, "## %s\n\n%s.\n\n", accounting.FollowedTitle, upperFirst(accounting.FollowedCaption))
		for i, f := range out.FollowedSteps {
			fmt.Fprintln(w, accounting.FollowedStepLine(i, f))
		}
		fmt.Fprintln(w)
	}
}

// printNextStepsText is the same block for `report --text`.
func printNextStepsText(w io.Writer, out reportOut) {
	fmt.Fprint(w, "NEXT STEPS (the actions that would save the most here)\n")
	for _, l := range reportNextStepsLines(out) {
		fmt.Fprintf(w, "   %s\n", l)
	}
	fmt.Fprintln(w)
	if len(out.FollowedSteps) > 0 {
		fmt.Fprintf(w, "%s (%s)\n", strings.ToUpper(accounting.FollowedTitle), accounting.FollowedCaption)
		for i, f := range out.FollowedSteps {
			fmt.Fprintf(w, "   %s\n", accounting.FollowedStepLine(i, f))
		}
		fmt.Fprintln(w)
	}
}

// upperFirst capitalises a sentence's first letter.
func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// reportNextStepsLines is the report's block body plus how fresh its
// context-log facts are.
func reportNextStepsLines(out reportOut) []string {
	lines := nextStepsLines(out.NextSteps, out.NextStepsPartial)
	if f := out.NextStepsFacts; f != nil && (f.Cached > 0 || f.Unread > 0) {
		line := fmt.Sprintf("Tool and MCP facts: %d session log(s) read now, %d unchanged from the cache", f.Read, f.Cached)
		if f.OldestCachedRead != "" {
			line += " (oldest read " + f.OldestCachedRead + ")"
		}
		if f.Unread > 0 {
			line += fmt.Sprintf(", %d new or changed left unread for time", f.Unread)
		}
		lines = append(lines, line+".")
	}
	return lines
}

// nextStepsFacts is how fresh the context-log facts are, summed over the
// harnesses with a readable log: counts and a date only.
type nextStepsFacts struct {
	Read             int    `json:"logs_read"`
	Cached           int    `json:"logs_cached"`
	OldestCachedRead string `json:"oldest_cached_read,omitempty"`
	Unread           int    `json:"logs_unread"`
}

// factsFreshness sums the report's context-log reads; nil when no harness has
// a readable log.
func factsFreshness(collect func(core.NamedCaps) fixedSessions) *nextStepsFacts {
	var f *nextStepsFacts
	var oldest time.Time
	for _, h := range core.AllHarnessCaps() {
		if _, ok := fixedContextReaders[h.Caps.ContextLogFormat]; !ok {
			continue
		}
		r := collect(h)
		if f == nil {
			f = &nextStepsFacts{}
		}
		f.Read += r.fresh
		f.Cached += r.cached
		f.Unread += r.unread
		if !r.oldestCached.IsZero() && (oldest.IsZero() || r.oldestCached.Before(oldest)) {
			oldest = r.oldestCached
		}
	}
	if f != nil && !oldest.IsZero() {
		f.OldestCachedRead = oldest.UTC().Format("2006-01-02 15:04 UTC")
	}
	return f
}

// printSessionNextSteps writes the block under the session tree, from the
// events the tree already read plus the skip and main-work logs. The tool and
// MCP steps need the transcript read and stay in `downshift report`.
func printSessionNextSteps(w io.Writer) {
	plan := sessionNextSteps(time.Now())
	fmt.Fprintf(w, "\nNext steps (last %d days; `downshift report` adds the tool, MCP and effort steps)\n", defaultReportDays)
	for _, l := range nextStepsLines(plan.Steps, plan.Partial) {
		fmt.Fprintf(w, "  %s\n", l)
	}
}
