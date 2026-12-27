// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

// Evidence the steps cite. The effort figure is the study's, never this
// user's saving.
const (
	ToolsDenyEvidence = "docs/evidence/tools-deny-study-2026-12-09.md"
	EffortEvidence    = "docs/evidence/effort-study-2026-12-10.md"
	effortStudyGain   = "a study measured 8.2% [3.1%, 12.8%] fewer billable tokens at `low` vs `medium` session effort on a mid-tier model, two tasks"
	// effortSmallNotMeasured qualifies the study for small-tier children: it
	// ran no small-tier model.
	effortSmallNotMeasured = "the saving on small-tier children is not measured"
	// DenyUnusedCommand previews the deny; nothing is written without --yes.
	DenyUnusedCommand = "downshift tools deny-unused --scope user --dry-run"
)

// effortRank orders the effort vocabulary; medium and above is "medium or higher".
var effortRank = map[string]int{"low": 1, "medium": 2, "high": 3, "xhigh": 4, "max": 5}

// perTurnSize is a size resent every turn: tokens when the ratio is
// calibrated (an estimate), else the measured characters.
// A size with no calibrated ratio has no token figure, so it is unmeasured.
func perTurnSize(tokens int64, chars int) (gain, unit, basis, kind string) {
	if tokens > 0 {
		return fmt.Sprintf("≈%s tokens per turn of cache reads, not billable tokens; %s", readout.ShortTokens(tokens), BasisEstimated),
			"cache-read tokens per turn", BasisEstimated, KindTokens
	}
	return fmt.Sprintf("%d characters of definitions per turn, no token ratio calibrated yet; %s", chars, BasisMeasured),
		"characters per turn", BasisMeasured, KindUnmeasured
}

func unusedToolsStep(f UnusedToolsFact) (NextStep, bool) {
	if f.Tools <= 0 {
		return NextStep{}, false
	}
	gain, unit, basis, kind := perTurnSize(f.Tokens, f.Chars)
	return NextStep{
		ID: StepDenyUnusedTools, Harness: f.Harness,
		Title:   fmt.Sprintf("%s: deny the %s no session called in %d sessions observed; if a task later needs one, re-allow it by removing it from the permissions deny list in the harness settings (the command has no undo)", f.Harness, stepPlural(f.Tools, "built-in tool"), f.Sessions),
		Command: DenyUnusedCommand, Gain: gain, Unit: unit, Basis: basis, Kind: kind, Tokens: f.Tokens,
		Evidence: ToolsDenyEvidence, Estimate: f.Tokens > 0,
	}, true
}

func unusedMCPStep(f UnusedMCPFact) (NextStep, bool) {
	if f.Server == "" || f.Chars <= 0 {
		return NextStep{}, false
	}
	gain, unit, basis, kind := perTurnSize(f.Tokens, f.Chars)
	return NextStep{
		ID: StepUnusedMCP, Harness: f.Harness,
		Title: fmt.Sprintf("%s: the MCP server `%s` was loaded in %s and called in none; disable or defer it in the harness's MCP settings (Downshift does not do this for you); if a task later needs it, enable it again there",
			f.Harness, f.Server, stepPlural(f.Sessions, "session")),
		Gain: gain, Unit: unit, Basis: basis, Kind: kind, Tokens: f.Tokens, Estimate: f.Tokens > 0,
	}, true
}

func rareMCPStep(f RareMCPFact) (NextStep, bool) {
	if f.Server == "" || f.Chars <= 0 || f.Sessions <= 0 || f.CalledSessions <= 0 {
		return NextStep{}, false
	}
	gain, unit, basis, kind := perTurnSize(f.Tokens, f.Chars)
	return NextStep{
		ID: StepRareMCP, Harness: f.Harness,
		Title: fmt.Sprintf("%s: the MCP server `%s` was loaded in %s and called in only %s; consider deferring or disabling it in the harness's MCP settings (Downshift does not do this for you); if a task needs it, enable it again there",
			f.Harness, f.Server, stepPlural(f.Sessions, "session"), stepPlural(f.CalledSessions, "session")),
		Gain: gain, Unit: unit, Basis: basis, Kind: kind, Tokens: f.Tokens, Estimate: f.Tokens > 0,
	}, true
}

// minCountStep is the fewest calls a count-only step needs to be shown: a
// handful of calls is noise and would take a slot from a larger step.
const minCountStep = 20

func shellChainStep(f ShellChainFact) (NextStep, bool) {
	if f.Calls < minCountStep {
		return NextStep{}, false
	}
	gain := fmt.Sprintf("%s, %s; token saving not measured: a command run apart can take more turns", stepPlural(f.Calls, "call"), BasisMeasured)
	if f.PostRun {
		gain += "; the post-run hook still cuts their large outputs"
	}
	return NextStep{
		ID: StepShellChains, Harness: f.Harness,
		Title: fmt.Sprintf("%s: have the agent run test, build and git commands on their own, not inside a pipe, chain or redirect, so the hook can wrap them in the Compactor",
			f.Harness),
		Gain: gain, Unit: "calls", Basis: BasisMeasured, Kind: KindUnmeasured,
	}, true
}

func mainWorkStep(f MainWorkFact) (NextStep, bool) {
	if f.Frontier < minCountStep {
		return NextStep{}, false
	}
	return NextStep{
		ID: StepMainWork, Harness: f.Harness,
		Title: fmt.Sprintf("%s: the main session made %d read/search/shell calls on a frontier model; delegate that work to a subagent whose prompt starts with `[tier=small]`; the gain is quota (rate-limit units), not tokens",
			f.Harness, f.Frontier),
		Gain: fmt.Sprintf("%d calls, %s; token saving not measured: delegating moves the work to a cheaper tier (quota), not fewer tokens, and each spawn has its own token cost", f.Frontier, BasisMeasured),
		Unit: "calls", Basis: BasisMeasured, Kind: KindQuota,
	}, true
}

// effortStep suggests `low` only when small-tier children ran at medium or
// higher; with no model ranked it shows the distribution alone. Downshift
// never lowers effort itself: the orchestrator or the user chooses it.
func effortStep(f EffortFact) (NextStep, bool) {
	switch {
	case f.SmallHigh > 0:
		return NextStep{
			ID: StepEffort, Harness: f.Harness,
			Title: fmt.Sprintf("%s: %d of %d child runs on a small-tier model ran at medium effort or higher; choose `low` for mechanical spawns through the per-call effort or the agent definition's effort; Downshift applies the effort the orchestrator asks for and never lowers it itself",
				f.Harness, f.SmallHigh, f.Small),
			Gain: effortStudyGain + "; " + effortSmallNotMeasured + "; " + BasisStudy + ", not this machine's saving", Unit: "billable tokens (study)",
			Basis: BasisStudy, Kind: KindUnmeasured, Evidence: EffortEvidence, Estimate: true,
		}, true
	case f.TierKnown == 0 && len(f.ByLevel) > 0:
		return NextStep{
			ID: StepEffort, Harness: f.Harness,
			Title: fmt.Sprintf("%s: child runs by effort: %s; their model tier is unknown, so no effort is suggested",
				f.Harness, levelsText(f.ByLevel)),
			Gain: "child runs counted, " + BasisMeasured + "; for context, " + effortStudyGain + ", " + BasisStudy + ", not this machine's saving", Unit: "child runs",
			Basis: BasisMeasured, Kind: KindUnmeasured, Evidence: EffortEvidence, Estimate: false,
		}, true
	}
	return NextStep{}, false
}

func levelsText(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if effortRank[keys[i]] != effortRank[keys[j]] {
			return effortRank[keys[i]] < effortRank[keys[j]]
		}
		return keys[i] < keys[j]
	})
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s %d", k, m[k])
	}
	return strings.Join(parts, ", ")
}

func stepPlural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
