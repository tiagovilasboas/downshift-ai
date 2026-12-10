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

// ToolDenyEstimate is, for one harness, the tool definitions a deny list kept
// out of the main sessions' context. It is an estimate, never a measurement:
// each denied tool is priced at the length it had in the sessions that still
// loaded it, once per turn of a session that no longer did. The tools-deny
// study saw that saving as cache reads, billable tokens unchanged
// (docs/evidence/tools-deny-study-2026-12-09.md), so it is never added to the
// Compactor or to any billable-token figure. Tool names and counts only.
type ToolDenyEstimate struct {
	Harness   string `json:"harness"`
	Estimated bool   `json:"estimated"` // always true: priced from older sessions
	// CacheReadTokens is Chars over the chars-per-token ratio; 0 when no ratio
	// is calibrated (Chars still holds the length).
	CacheReadTokens int64    `json:"cache_read_tokens"`
	Chars           int64    `json:"chars"`
	Turns           int      `json:"turns"`    // main-session turns that ran without a denied tool
	Sessions        int      `json:"sessions"` // main sessions those turns belong to
	Tools           []string `json:"tools"`    // denied tools priced, sorted
	// Truncated says the read budget ran out before every log was read.
	Truncated bool `json:"truncated,omitempty"`
}

// ToolDenyInput is what EstimateToolDeny prices: the harness's main and
// subagent sessions, the deny list in force for each one, and the window.
type ToolDenyInput struct {
	Harness     string
	Sessions    []fixedcontext.Session
	Denied      func(fixedcontext.Session) map[string]bool
	Since       time.Time
	Calibration tokencalib.Calibration // fallback ratio when the sessions calibrate none
	Truncated   bool
}

// EstimateToolDeny prices every denied built-in tool absent from a main
// session's tool list in the window. A tool with no measured length (no read
// session loaded it in full) is skipped: no size is ever invented. A session
// without a logged tool list says nothing about absence and is skipped too.
func EstimateToolDeny(in ToolDenyInput) ToolDenyEstimate {
	out := ToolDenyEstimate{Harness: in.Harness, Estimated: true, Tools: []string{}, Truncated: in.Truncated}
	sizes := toolSizes(in.Sessions)
	priced := map[string]bool{}
	var main []fixedcontext.Session
	for _, s := range in.Sessions {
		if s.Subagent {
			continue
		}
		main = append(main, s)
		if len(s.Tools) == 0 || s.Turns == 0 || s.Start.Before(in.Since) || in.Denied == nil {
			continue
		}
		loaded := map[string]bool{}
		for _, t := range s.Tools {
			loaded[t.Name] = true
		}
		var perTurn int64
		for name := range in.Denied(s) {
			if size, ok := sizes[name]; ok && !loaded[name] {
				perTurn += int64(size)
				priced[name] = true
			}
		}
		if perTurn > 0 {
			out.Chars += perTurn * int64(s.Turns)
			out.Turns += s.Turns
			out.Sessions++
		}
	}
	for n := range priced {
		out.Tools = append(out.Tools, n)
	}
	sort.Strings(out.Tools)
	ratio := fixedcontext.Summarize(main).CharsPerToken
	if ratio <= 0 {
		ratio = in.Calibration.BytesPerToken
	}
	if ratio > 0 {
		out.CacheReadTokens = int64(math.Round(float64(out.Chars) / ratio))
	}
	return out
}

// toolSizes is the median length of each built-in tool over the sessions that
// loaded it in full (not deferred, not MCP), main and subagent alike.
func toolSizes(sessions []fixedcontext.Session) map[string]int {
	lens := map[string][]int{}
	for _, s := range sessions {
		for _, t := range s.Tools {
			if !t.Deferred && !t.MCP && t.Chars > 0 {
				lens[t.Name] = append(lens[t.Name], t.Chars)
			}
		}
	}
	out := make(map[string]int, len(lens))
	for n, v := range lens {
		sort.Ints(v)
		k := len(v)
		if k%2 == 1 {
			out[n] = v[k/2]
		} else {
			out[n] = (v[k/2-1] + v[k/2] + 1) / 2
		}
	}
	return out
}
