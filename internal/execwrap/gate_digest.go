// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// A fetch body past the hold limit (compressor.MaxProcessableBytes).
// The fetch families never store their raw output, so their stdout cannot be
// spooled (gate_spool.go). When the held stdout of a run whose format is
// compressor.FormatHTTPFetch passes the limit, the gate stops holding it: the
// rest of stdout only feeds a digest and the run prints its view and the
// marker. A binary body becomes one line (compressor.FetchDigest: byte
// count, sha256, first bytes); a text body keeps its first and last bytes
// and its first failure lines (compressor.FetchTextDigest). The held stderr is written out and later stderr passes straight
// through, as while spooling, except for a family whose stderr is a log the
// compressor rewrites (stderrLogFormats, wget -O -): that log stays held, up
// to the hold limit, and is printed rewritten after the summary. A response
// whose headers do not parse or whose status is 400 or more is released raw,
// as before.
// Once digesting, nothing is released early (HoldBound, a stderr byte): the
// bytes already digested cannot be replayed.

// fetchDigest reads a fetch body as it streams and prints its summary at the
// end: one line for a binary body, the capped view for a text one.
type fetchDigest interface {
	Write(p []byte)
	View() []byte
}

// newFetchDigest picks the digest for the held start of a fetch's stdout:
// binary first, then text. It reports false when neither reads it (headers
// that do not parse, a status of 400 or more).
func newFetchDigest(held []byte, hint compressor.CommandHint) (fetchDigest, bool) {
	if d, ok := compressor.NewFetchDigest(held, hint); ok {
		return d, true
	}
	if d, ok := compressor.NewFetchTextDigest(held, hint); ok {
		return d, true
	}
	return nil, false
}

// startDigest moves the held stdout into a digest when it is a fetch body. It reports false, leaving the held bytes as they were, otherwise.
// Callers hold g.mu.
func (g *gate) startDigest() bool {
	if g.merge || len(g.argv) == 0 {
		return false
	}
	format, hint := commandPlan(g.family, g.argv)
	if format != compressor.FormatHTTPFetch {
		return false
	}
	d, ok := newFetchDigest(g.buf.Bytes(), hint)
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
