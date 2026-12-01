// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "github.com/tiagovilasboas/downshift-ai/internal/compressor"

// A family outside stderrIsReport whose stderr is a log of a shape the
// compressor knows: wget -O - prints the body on stdout and its transfer log
// (timestamps, connection chatter, progress dots) on stderr. The held stderr is
// rewritten by that log's own lossless compressor, one line per transfer,
// whether or not stdout was compacted; any line it does not know stays, so a
// failure (404, a failed lookup, a refused connection) survives. The rewrite
// loses nothing, so it prints no marker and the raw log is never stored.
var stderrLogFormats = map[Family]compressor.Format{
	FamilyWget: compressor.FormatWgetDownload,
}

// compactStderrLog returns the family's held stderr log rewritten, or false
// when the family has no log format or the rewrite is not lossless and shorter.
func compactStderrLog(family Family, log []byte, exitCode int) (out []byte, ok bool) {
	f := stderrLogFormats[family]
	if f == "" || len(log) == 0 {
		return nil, false
	}
	defer func() {
		if recover() != nil {
			out, ok = nil, false // a compressor bug prints the raw log
		}
	}()
	r := compressor.CompressCommandOutput(log, f, exitCode)
	if !r.Applied || !compressor.IsLosslessReason(r.Reason) || len(r.Output) >= len(log) {
		return nil, false
	}
	return r.Output, true
}

// heldStderr is what the gate prints for its held stderr: the rewritten log
// when compactStderrLog applies, the held bytes otherwise.
func (g *gate) heldStderr(log []byte, exitCode int) []byte {
	if out, ok := compactStderrLog(g.family, log, exitCode); ok {
		return out
	}
	return log
}

// holdLog keeps a stderr write while a binary fetch body is digested
// (gate_digest.go), so the log can still be rewritten when the run ends. Past
// the hold limit the held log is written raw and later stderr passes through.
// It reports whether p was held. Callers hold g.mu.
func (g *gate) holdLog(p []byte) bool {
	if !g.digestLog {
		return false
	}
	if g.errBuf.Len()+len(p) <= compressor.MaxProcessableBytes {
		g.errBuf.Write(p)
		return true
	}
	g.digestLog = false
	g.passed += int64(g.errBuf.Len())
	_, _ = g.err.Write(g.errBuf.Bytes())
	g.errBuf.Reset()
	return false
}
