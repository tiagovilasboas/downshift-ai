// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// A binary fetch body past the hold limit (compressor.MaxProcessableBytes).
// The fetch families never store their raw output, so their stdout cannot be
// spooled (gate_spool.go). When the held stdout of a run whose format is
// compressor.FormatHTTPFetch already shows a binary body, the gate stops
// holding it: the rest of stdout only feeds a compressor.FetchDigest (byte
// count, sha256, first bytes) and the run prints the summary line and the
// marker. The held stderr is written out and later stderr passes straight
// through, as while spooling, except for a family whose stderr is a log the
// compressor rewrites (stderrLogFormats, wget -O -): that log stays held, up
// to the hold limit, and is printed rewritten after the summary. A body that
// is text is released raw, as before.
// Once digesting, nothing is released early (HoldBound, a stderr byte): the
// bytes already digested cannot be replayed.

// startDigest moves the held stdout into a digest when it is a binary fetch
// body. It reports false, leaving the held bytes as they were, otherwise.
// Callers hold g.mu.
func (g *gate) startDigest() bool {
	if g.merge || len(g.argv) == 0 {
		return false
	}
	format, hint := commandPlan(g.family, g.argv)
	if format != compressor.FormatHTTPFetch {
		return false
	}
	d, ok := compressor.NewFetchDigest(g.buf.Bytes(), hint)
	if !ok {
		return false
	}
	if stderrLogFormats[g.family] != "" {
		g.digestLog = true
		g.buf, g.order = bytes.Buffer{}, nil // errBuf keeps the log
	} else {
		g.eachHeld(func(isErr bool, b []byte) {
			if isErr {
				g.passed += int64(len(b))
				_, _ = g.err.Write(b)
			}
		})
		g.dropHeld()
	}
	if g.timer != nil {
		g.timer.Stop()
	}
	g.digest = d
	return true
}

// finishDigest prints the digest's view and the marker, then the held log,
// rewritten when it can be. Callers hold g.mu.
func (g *gate) finishDigest(exitCode int) (raw, emitted int64, compacted, folded bool, passthrough string) {
	view := g.digest.View()
	g.digest = nil
	out := append(view, Marker(int(g.nOut), len(view))...)
	_, _ = g.out.Write(out)
	log := g.heldStderr(g.errBuf.Bytes(), exitCode)
	_, _ = g.err.Write(log)
	g.dropHeld()
	g.digestLog = false
	return g.nOut + g.nErr, int64(len(out)+len(log)) + g.passed, true, false, ""
}
