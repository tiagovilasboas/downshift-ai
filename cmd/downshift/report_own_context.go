// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// fixedSessions is what one read of a harness's context log returned.
type fixedSessions struct {
	sessions  []fixedcontext.Session
	truncated bool
}

// fixedSessionCache holds, per harness, the single fixedcontext.Collect read the
// report does, shared by the tool-deny and own-context estimates so no
// transcript is read twice.
type fixedSessionCache map[string]fixedSessions

func (c fixedSessionCache) collect(h core.NamedCaps, home string, days int, now time.Time) fixedSessions {
	if got, ok := c[h.Harness]; ok {
		return got
	}
	read := fixedContextReaders[h.Caps.ContextLogFormat]
	root := filepath.Join(home, filepath.FromSlash(h.Caps.ContextLogDir))
	back := max(days, fixedContextDays)
	got, _, truncated := fixedcontext.Collect(root, now.AddDate(0, 0, -back), toolDenySessions, now.Add(fixedContextBudget), read)
	r := fixedSessions{sessions: got, truncated: truncated || len(got) >= toolDenySessions}
	c[h.Harness] = r
	return r
}

// ownContextEstimates sizes, per harness with a readable context log, the
// Downshift definitions its main sessions carried in the window. A harness
// with no log reader, or with nothing of Downshift's in its logs, is left out.
func ownContextEstimates(home string, days int, now time.Time, calib tokencalib.Calibration, cache fixedSessionCache) []accounting.OwnContextEstimate {
	out := []accounting.OwnContextEstimate{}
	if home == "" {
		return out
	}
	for _, h := range core.AllHarnessCaps() {
		if _, ok := fixedContextReaders[h.Caps.ContextLogFormat]; !ok {
			continue
		}
		got := cache.collect(h, home, days, now)
		est := accounting.EstimateOwnContext(accounting.OwnContextInput{
			Harness: h.Harness, Sessions: got.sessions, Since: now.AddDate(0, 0, -days),
			Calibration: calib, Truncated: got.truncated,
		})
		if est.Turns > 0 {
			out = append(out, est)
		}
	}
	return out
}

// ownContextText is the report line: the cost side of the tool-deny line, an
// estimate in cache reads, apart from every measured saving. It says what is
// not measured instead of guessing a size for it.
func ownContextText(e accounting.OwnContextEstimate) string {
	size := fmt.Sprintf("≈%s cache-read tokens", readout.ShortTokens(e.CacheReadTokens))
	if e.CacheReadTokens == 0 {
		size = fmt.Sprintf("%d characters of definitions (no calibrated ratio)", e.Chars)
	}
	line := fmt.Sprintf("%s: Downshift's own context (estimated): %s over %s in %s, MCP tool definitions only; skills, MCP instructions and mod agents not measured. Cache reads, not billable tokens; not in the totals above",
		e.Harness, size, plural(e.Turns, "turn"), plural(e.Sessions, "session"))
	if e.Truncated {
		line += "; not every log was read, a lower bound"
	}
	return line
}

// ownContextNet is the one-phrase balance of the two estimates for a harness:
// what denied tools avoided minus what Downshift's definitions cost. It is
// empty unless both sides have a token figure.
func ownContextNet(harness string, deny []accounting.ToolDenyEstimate, own []accounting.OwnContextEstimate) string {
	for _, d := range deny {
		for _, o := range own {
			if d.Harness != harness || o.Harness != harness || d.CacheReadTokens == 0 || o.CacheReadTokens == 0 {
				continue
			}
			net := d.CacheReadTokens - o.CacheReadTokens
			sign := "+"
			if net < 0 {
				sign, net = "-", -net
			}
			return fmt.Sprintf("%s: net of the two estimates ≈%s%s cache-read tokens (avoided by deny minus Downshift's own context; an estimate of estimates, over different turns)",
				harness, sign, readout.ShortTokens(net))
		}
	}
	return ""
}

// printOwnContextText prints the own-context lines, then the net phrase, right
// after the tool-deny lines.
func printOwnContextText(w io.Writer, data reportOut) {
	for _, e := range data.OwnContext {
		fmt.Fprintf(w, "   %s\n", ownContextText(e))
		if net := ownContextNet(e.Harness, data.ToolDeny, data.OwnContext); net != "" {
			fmt.Fprintf(w, "   %s\n", net)
		}
	}
}

func printOwnContextMarkdown(w io.Writer, data reportOut) {
	for _, e := range data.OwnContext {
		fmt.Fprintf(w, "_%s._\n\n", ownContextText(e))
		if net := ownContextNet(e.Harness, data.ToolDeny, data.OwnContext); net != "" {
			fmt.Fprintf(w, "_%s._\n\n", net)
		}
	}
}
