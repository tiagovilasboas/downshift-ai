// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

// reportHeadline is the one-line answer to "how much did I save in this
// window, net, and how much of it is verified". Every figure is read from the
// numbers the report already holds; nothing is recomputed.
type reportHeadline struct {
	Window    string `json:"window"`
	NetTokens int64  `json:"net_tokens"`
	NetBytes  int64  `json:"net_bytes"`
	// VerifiedShare is honored / (honored + unverified + not found) over the
	// post-run cuts, counted by runs (VerifiedBasis); nil when the check did
	// not run or found no post-run cut.
	VerifiedShare           *float64 `json:"verified_share,omitempty"`
	VerifiedBasis           string   `json:"verified_basis,omitempty"`
	UnverifiedBytes         int64    `json:"unverified_bytes"`
	NotFoundBytes           int64    `json:"not_found_bytes"`
	MissingCostEstimateByte int64    `json:"missing_cost_estimate_bytes"`
}

// buildReportHeadline reads the headline from the finished report data; nil
// when the window has no Compactor run. Call it after DataQuality is set.
func buildReportHeadline(out reportOut) *reportHeadline {
	c := out.Numbers.Compactor
	if c.Commands == 0 {
		return nil
	}
	h := &reportHeadline{
		Window: out.Numbers.Scope.Label(), NetTokens: c.Tokens, NetBytes: c.SavedBytes,
		UnverifiedBytes: c.UnverifiedBytes, NotFoundBytes: c.NotHonoredBytes,
		MissingCostEstimateByte: out.DataQuality.MissingCostUpperBytes,
	}
	if c.Honor != nil {
		if total := c.Honor.Honored + c.Honor.Unverified + c.Honor.NotFound; total > 0 {
			share := math.Round(1000*float64(c.Honor.Honored)/float64(total)) / 1000
			h.VerifiedShare, h.VerifiedBasis = &share, "runs"
		}
	}
	return h
}

// Line is the headline as one sentence; the trust and estimate clauses are
// left out when they do not apply.
func (h *reportHeadline) Line() string {
	if h == nil {
		return ""
	}
	line := fmt.Sprintf("Net saved, %s: %s tokens (%s)", h.Window, readout.ShortTokens(h.NetTokens), accounting.FormatBytes(h.NetBytes))
	if h.VerifiedShare != nil {
		line += fmt.Sprintf(" · %.0f%% of post-run cuts (by runs) verified against the transcript", 100**h.VerifiedShare)
	}
	if h.MissingCostEstimateByte > 0 {
		line += fmt.Sprintf(" · own context not yet logged: ~%s (estimate, not subtracted)", accounting.FormatBytes(h.MissingCostEstimateByte))
	}
	return line
}
