// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"math"
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// OwnContextEstimate is, for one harness, what Downshift's own definitions
// cost by sitting in the main sessions' context: the other side of
// ToolDenyEstimate. It is an estimate, never a measurement, and counts cache
// reads, not billable tokens, so it is never subtracted from the Compactor or
// from any billable-token figure. It sizes only what the session log lets the
// reader attribute to Downshift (its MCP tool definitions loaded in full);
// MCP server instructions, installed skills and the agents mod are not
// separable in the log and are not measured. Names and lengths only.
type OwnContextEstimate struct {
	Harness   string `json:"harness"`
	Estimated bool   `json:"estimated"` // always true: sized from the logged first turn
	// PerTurnChars is the median length of the own definitions per session;
	// PerTurnTokens is that over the chars-per-token ratio (0 when none is calibrated).
	PerTurnChars  int64 `json:"per_turn_chars"`
	PerTurnTokens int64 `json:"per_turn_tokens"`
	// CacheReadTokens is PerTurnChars x Turns over the ratio; 0 when no ratio is calibrated.
	CacheReadTokens int64 `json:"cache_read_tokens"`
	Chars           int64 `json:"chars"`
	Turns           int   `json:"turns"`    // main-session turns that carried the definitions
	Sessions        int   `json:"sessions"` // main sessions those turns belong to
	// Truncated says the read budget ran out before every log was read.
	Truncated bool `json:"truncated,omitempty"`
}

// OwnContextInput is what EstimateOwnContext sizes.
type OwnContextInput struct {
	Harness     string
	Sessions    []fixedcontext.Session
	Since       time.Time
	Calibration tokencalib.Calibration // fallback ratio when the sessions calibrate none
	Truncated   bool
}

// EstimateOwnContext sizes the definitions the adapter classified as
// Downshift's own (fixedcontext.KindOwnTools) in the main sessions of the
// window. A session whose log does not carry the first request, or carries no
// own definition, adds nothing: no size is invented. Zero turns gives a zero
// estimate (Turns == 0), which the caller leaves out.
func EstimateOwnContext(in OwnContextInput) OwnContextEstimate {
	out := OwnContextEstimate{Harness: in.Harness, Estimated: true, Truncated: in.Truncated}
	var main []fixedcontext.Session
	var sizes []int
	var turns int
	for _, s := range in.Sessions {
		if s.Subagent {
			continue
		}
		main = append(main, s)
		if !s.Logged || s.Turns == 0 || s.Start.Before(in.Since) {
			continue
		}
		own := 0
		for _, p := range s.Parts {
			if p.Kind == fixedcontext.KindOwnTools {
				own += p.Chars
			}
		}
		if own > 0 {
			sizes = append(sizes, own)
			turns += s.Turns
		}
	}
	if turns == 0 {
		return out
	}
	sort.Ints(sizes)
	k := len(sizes)
	size := sizes[k/2]
	if k%2 == 0 {
		size = (sizes[k/2-1] + sizes[k/2] + 1) / 2
	}
	out.PerTurnChars, out.Turns, out.Sessions = int64(size), turns, k
	out.Chars = out.PerTurnChars * int64(turns)
	ratio := fixedcontext.Summarize(main).CharsPerToken
	if ratio <= 0 {
		ratio = in.Calibration.BytesPerToken
	}
	if ratio > 0 {
		out.PerTurnTokens = int64(math.Round(float64(out.PerTurnChars) / ratio))
		out.CacheReadTokens = int64(math.Round(float64(out.Chars) / ratio))
	}
	return out
}
