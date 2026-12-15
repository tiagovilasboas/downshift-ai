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
	// fresh and cached count the logs read now and taken from the per-log
	// cache; oldestCached is when the oldest cached one was read (zero: none).
	fresh, cached int
	oldestCached  time.Time
	unread        int // new or changed logs the budget left unread
}

// reportFixedContextBudget bounds the logs a report reads afresh. Logs the
// cache already holds (unchanged mtime and size) cost no budget, so a report
// after a complete one gives the same facts however short the budget.
var reportFixedContextBudget = 10 * time.Second

// fixedSessionCache holds, per harness, the single read of its context log the
// report does, shared by the tool-deny, own-context and Next steps facts so no
// transcript is read twice. disk is the per-log cache across reports
// (fixed_context_cache.go); nil reads every log.
type fixedSessionCache struct {
	reads map[string]fixedSessions
	disk  *fixedContextCache
}

// newFixedSessionCache is the report's cache, backed by the on-disk per-log cache.
func newFixedSessionCache() fixedSessionCache {
	return fixedSessionCache{reads: map[string]fixedSessions{}, disk: loadFixedContextCache()}
}

func (c fixedSessionCache) collect(h core.NamedCaps, home string, days int, now time.Time) fixedSessions {
	if got, ok := c.reads[h.Harness]; ok {
		return got
	}
	read := fixedContextReaders[h.Caps.ContextLogFormat]
	root := filepath.Join(home, filepath.FromSlash(h.Caps.ContextLogDir))
	back := max(days, fixedContextDays)
	deadline := now.Add(reportFixedContextBudget)
	var r fixedSessions
	for _, f := range fixedcontext.List(root, now.AddDate(0, 0, -back)) {
		if len(r.sessions) >= toolDenySessions {
			r.truncated = true
			break
		}
		if e, ok := c.disk.lookupOrNil(h.Harness, f); ok {
			r.cached++
			if t := time.Unix(e.ReadAt, 0); r.oldestCached.IsZero() || t.Before(r.oldestCached) {
				r.oldestCached = t
			}
			if e.OK {
				r.sessions = append(r.sessions, e.Session)
			}
			continue
		}
		if time.Now().After(deadline) {
			r.truncated = true // a new or changed log left unread
			r.unread++
			continue
		}
		r.fresh++
		s, ok := read(f.Path)
		c.disk.storeOrNil(h.Harness, f, s, ok, now)
		if ok {
			r.sessions = append(r.sessions, s)
		}
	}
	c.reads[h.Harness] = r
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
			Calibration: calib.For(h.Harness, ""), Truncated: got.truncated,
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
