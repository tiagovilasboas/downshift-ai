// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import "sort"

// MaxNextSteps caps the Next steps block: a short list the dev can act on.
const MaxNextSteps = 5

// Basis says where a step's gain comes from.
const (
	BasisMeasured  = "measured here"  // counted in this machine's logs
	BasisEstimated = "estimated here" // derived from this machine's logs with a ratio
	BasisStudy     = "study evidence" // a published study, not this user's saving
)

// Kind says what kind of gain a step offers, so the list never reads every
// step as a token saving.
const (
	KindTokens     = "tokens"     // a token figure from this machine's logs (estimated)
	KindQuota      = "quota"      // moves work to a cheaper tier: quota, not fewer tokens
	KindUnmeasured = "unmeasured" // no token saving measured here (a count, a size, a study)
)

// Step ids, stable for JSON readers.
const (
	StepDenyUnusedTools = "deny-unused-tools"
	StepUnusedMCP       = "unused-mcp-server"
	StepRareMCP         = "rare-mcp-server"
	StepShellChains     = "unwrapped-shell-chains"
	StepMainWork        = "main-session-frontier-work"
	StepEffort          = "child-effort"
	StepUncutOutput     = "uncut-output"
	StepRepeatedOutput  = "repeated-output"
)

// NextStep is one action this machine's data points to: what to do, the exact
// command when one is verified (empty otherwise), and the gain with its unit
// and basis. Not every step saves tokens: some carry an estimated token figure,
// some only study evidence, and some only a count whose token saving is not
// measured (delegation saves quota, not tokens). Tokens is the ranking figure;
// 0 when the step has no token number, and such steps rank after the others.
type NextStep struct {
	ID       string `json:"id"`
	Harness  string `json:"harness"`
	Title    string `json:"title"`
	Command  string `json:"command,omitempty"`
	Gain     string `json:"gain"`
	Unit     string `json:"unit"`
	Basis    string `json:"basis"`
	Kind     string `json:"kind"`
	Tokens   int64  `json:"tokens_per_turn,omitempty"`
	Evidence string `json:"evidence,omitempty"`
	Estimate bool   `json:"estimate"`
}

// UnusedToolsFact: built-in tools loaded but never called and not yet denied.
type UnusedToolsFact struct {
	Harness  string
	Tools    int
	Sessions int
	Chars    int   // per turn, summed over the tools
	Tokens   int64 // Chars over the calibrated ratio; 0 when not calibrated
}

// UnusedMCPFact: the largest MCP server carried in full and never called.
type UnusedMCPFact struct {
	Harness, Server string
	Sessions        int
	Chars           int
	Tokens          int64 // 0 when not calibrated
}

// RareMCPFact: the largest MCP server carried in full and called rarely.
type RareMCPFact struct {
	Harness, Server                 string
	Sessions, CalledSessions, Chars int
	Tokens                          int64 // 0 when not calibrated
}

// ShellChainFact: shell calls the hook left unwrapped because an allowlisted
// command sat inside a pipe, chain or redirect it cannot rewrite.
type ShellChainFact struct {
	Harness string
	Calls   int
	PostRun bool // the harness's post-run hook still cuts large shell outputs
}

// MainWorkFact: mechanical calls the main session made on a frontier model.
type MainWorkFact struct {
	Harness  string
	Frontier int64
}

// EffortFact: the effort children ran at, as their end records report it.
type EffortFact struct {
	Harness   string
	ByLevel   map[string]int // child ends by effort level
	TierKnown int            // child ends whose model the catalog ranks
	Small     int            // of those, on a small-tier model
	SmallHigh int            // of those, at medium effort or higher
}

// NextStepsInput is everything the ranking reads; gathered at the edge.
type NextStepsInput struct {
	UnusedTools []UnusedToolsFact
	UnusedMCP   []UnusedMCPFact
	RareMCP     []RareMCPFact
	ShellChains []ShellChainFact
	MainWork    []MainWorkFact
	Effort      []EffortFact
	Uncut       []UncutFact
	Repeats     []RepeatFact
	// Partial: some source was read only in part (time budget), so a step
	// may be missing.
	Partial bool
}

// NextStepsPlan is the ranked block.
type NextStepsPlan struct {
	Steps   []NextStep `json:"next_steps"`
	Partial bool       `json:"next_steps_partial"`
}

// RankNextSteps builds one step per applicable fact, puts the token steps
// (Kind tokens, a token figure) first (largest first) and the rest after in a fixed order
// (repeated output, uncut output, shell chains, main-session work, effort, then sizes without a token ratio),
// and keeps at most MaxNextSteps. Pure: a fact with nothing to act on yields
// no step, and nothing is invented for a missing number.
func RankNextSteps(in NextStepsInput) NextStepsPlan {
	steps := ApplicableSteps(in)
	order := map[string]int{StepRepeatedOutput: 0, StepUncutOutput: 1, StepShellChains: 2, StepMainWork: 3, StepEffort: 4, StepDenyUnusedTools: 5, StepUnusedMCP: 6, StepRareMCP: 7}
	sort.SliceStable(steps, func(i, j int) bool {
		a, b := steps[i], steps[j]
		if (a.Kind == KindTokens) != (b.Kind == KindTokens) {
			return a.Kind == KindTokens
		}
		if a.Tokens != b.Tokens {
			return a.Tokens > b.Tokens
		}
		if order[a.ID] != order[b.ID] {
			return order[a.ID] < order[b.ID]
		}
		return a.Harness < b.Harness
	})
	if len(steps) > MaxNextSteps {
		steps = steps[:MaxNextSteps]
	}
	if steps == nil {
		steps = []NextStep{}
	}
	return NextStepsPlan{Steps: steps, Partial: in.Partial}
}

// ApplicableSteps is every step the facts call for, uncapped and unranked:
// what "the step still applies" means when a shown step is judged followed.
func ApplicableSteps(in NextStepsInput) []NextStep {
	var steps []NextStep
	for _, f := range in.UnusedTools {
		if s, ok := unusedToolsStep(f); ok {
			steps = append(steps, s)
		}
	}
	for _, f := range in.UnusedMCP {
		if s, ok := unusedMCPStep(f); ok {
			steps = append(steps, s)
		}
	}
	for _, f := range in.RareMCP {
		if s, ok := rareMCPStep(f); ok {
			steps = append(steps, s)
		}
	}
	for _, f := range in.ShellChains {
		if s, ok := shellChainStep(f); ok {
			steps = append(steps, s)
		}
	}
	for _, f := range in.MainWork {
		if s, ok := mainWorkStep(f); ok {
			steps = append(steps, s)
		}
	}
	for _, f := range in.Effort {
		if s, ok := effortStep(f); ok {
			steps = append(steps, s)
		}
	}
	for _, f := range in.Uncut {
		if s, ok := uncutStep(f); ok {
			steps = append(steps, s)
		}
	}
	for _, f := range in.Repeats {
		if s, ok := repeatStep(f); ok {
			steps = append(steps, s)
		}
	}
	return steps
}

// EffortAtLeastMedium says whether level is medium or a higher known level.
func EffortAtLeastMedium(level string) bool { return effortRank[level] >= effortRank["medium"] }

// KnownEffort says whether level is in the cross-harness effort vocabulary.
func KnownEffort(level string) bool { return effortRank[level] > 0 }
