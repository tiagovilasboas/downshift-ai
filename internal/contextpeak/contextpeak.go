// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package contextpeak holds the policy for warning when an agent's context
// grows large: the threshold, the opt-out and the note text. It reads only the
// environment; adapters measure the context and shared hook code applies this.
//
// The threshold is a heuristic, not a limit. Research finds no fixed point:
// quality falls gradually as context grows, by model and task (Chroma "Context
// Rot" 2025, RULER, NoLiMa), and Anthropic's multi-agent write-up notes its lead
// agent's context is truncated past 200k tokens. Local Claude Code data: a
// subagent's peak context has p50 92k and p90 188k tokens, so the 200k default
// flags the top tail of subagents.
package contextpeak

import (
	"os"
	"strconv"
	"strings"
)

const (
	// ThresholdEnv overrides the token count a context must exceed to warn.
	ThresholdEnv = "DOWNSHIFT_CONTEXT_PEAK_THRESHOLD"
	// NudgeEnv set to "0" turns the context-peak notes off.
	NudgeEnv = "DOWNSHIFT_CONTEXT_PEAK_NUDGE"
	// DefaultThreshold is used when ThresholdEnv is unset, invalid or <= 0.
	DefaultThreshold int64 = 200000
)

// MaxTokens is above any model's context window: a larger count (an overflow, a
// corrupt row) is not a reading.
const MaxTokens int64 = 100_000_000

// Threshold is the token count a context must exceed to warn.
func Threshold() int64 {
	raw := strings.TrimSpace(os.Getenv(ThresholdEnv))
	if raw == "" {
		return DefaultThreshold
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return DefaultThreshold
	}
	return n
}

// NudgeOn is false only when NudgeEnv is "0".
func NudgeOn() bool {
	return strings.TrimSpace(os.Getenv(NudgeEnv)) != "0"
}

// Over reports a context above the threshold. It does not read NudgeOn: a
// caller that only measures still knows the context is large. A count past
// MaxTokens is a broken reading, never a large context.
func Over(tokens int64) bool {
	return tokens > Threshold() && tokens <= MaxTokens
}

// SubagentNote is the note for a subagent whose largest turn read peak tokens.
func SubagentNote(peak int64) string {
	return "downshift: this subagent's context peaked at " + kTokens(peak) +
		" tokens. Quality tends to fall as context grows (a heuristic, not a hard limit). " +
		"Split the next task like this into smaller parts."
}

// OrchestratorNote is the note for a main session whose context is ctx tokens.
func OrchestratorNote(ctx int64) string {
	return "downshift: this session's context is " + kTokens(ctx) +
		" tokens. Quality tends to fall as context grows (a heuristic, not a hard limit). " +
		"Delegate exploration to subagents and keep their reports short."
}

// kTokens renders a count as "~212k", or the plain number below 1000.
func kTokens(n int64) string {
	if n < 1000 {
		return strconv.FormatInt(n, 10)
	}
	return "~" + strconv.FormatInt((n+500)/1000, 10) + "k"
}
