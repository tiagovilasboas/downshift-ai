// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// markerPrefix starts the marker line compactSafely appends to a summary.
const markerPrefix = "[downshift compact: "

// shortMarkerPrefix starts the short marker of a small kept output: the line is
// the retrieve command itself, with neither byte counts nor a session flag.
const shortMarkerPrefix = "[downshift retrieve "

// shortMarkerBelow is the raw size under which MarkerWithID prints the short
// form. It matches the 16 KiB pre-run threshold: under it the counts tell the
// reader little that the summary does not, and the long marker costs about 60
// bytes more. Larger outputs keep the counts and the session flag (the session
// charges the read-back).
var shortMarkerBelow = 16384

// MarkerWithID is the marker of a compacted run whose raw output was kept: it
// tells the reader which id to pass to `downshift retrieve`. A small output
// (raw under shortMarkerBelow) gets `[downshift retrieve <id>]`; the id is
// resolved store-wide, so the session flag is not needed to find the entry
// (a read without it is charged by id, see splitRetrievals).
func MarkerWithID(raw, summary int, id string) string {
	if raw < shortMarkerBelow {
		if i := strings.LastIndexByte(id, ' '); i >= 0 {
			id = id[i+1:]
		}
		return shortMarkerPrefix + id + "]\n"
	}
	return fmt.Sprintf("[downshift compact: %d to %d bytes; downshift retrieve %s]\n", raw, summary, id)
}

// markerIndex is the index of the last marker line start in out (long or short
// form), -1 when there is none.
func markerIndex(out []byte) int {
	return max(bytes.LastIndex(out, []byte(markerPrefix)), bytes.LastIndex(out, []byte(shortMarkerPrefix)))
}

// hasMarkerPrefix reports whether line starts with either marker form.
func hasMarkerPrefix(line string) bool {
	return strings.HasPrefix(line, markerPrefix) || strings.HasPrefix(line, shortMarkerPrefix)
}

// minUnkeptGain is the least a cut must save when no copy of the original is
// kept: a smaller saving is not worth a lossy cut with no way back.
const minUnkeptGain = 64

// unkeptTiny reports whether out is a cut that kept no original (the plain
// marker) and saves under minUnkeptGain bytes of raw.
func unkeptTiny(raw, out []byte) bool {
	i := bytes.LastIndex(out, []byte(markerPrefix))
	return i >= 0 && bytes.Contains(out[i:], []byte("original not kept]")) && len(raw)-len(out) < minUnkeptGain
}

// longestHintID is the longest retrieve argument a marker can carry: the
// session flag and the id. keepRawFor sizes its guard with it before storing, so
// a copy is never stored and then denied by a marker that came out too long.
const longestHintID = "--session=000000000000 000000000000"

// keepRaw offers the raw held bytes to keep (Options.Keep) and, when it
// stores them, swaps the trailing marker of out for MarkerWithID. Keep never
// fails the run: a panic, a false return or an out without a marker leaves out
// unchanged.
func keepRaw(keep func(raw []byte) (string, bool), raw, out []byte) []byte {
	return keepRawFor(FamilyNone, 0, keep, raw, out)
}

// keepRawFor is keepRaw for a run of family that exited with exitCode. A family
// in noFoldStored keeps its summary whole: its lines are not a log's repeats.
// A zero exit also gets the kept form of a pass summary (compressor.ShortenPass).
func keepRawFor(family Family, exitCode int, keep func(raw []byte) (string, bool), raw, out []byte) (res []byte) {
	res = out
	defer func() {
		if recover() != nil {
			res = out
		}
	}()
	if keep == nil {
		return out
	}
	i := bytes.LastIndex(out, []byte(markerPrefix))
	if i < 0 {
		return out
	}
	summary := out[:i]
	if exitCode == 0 {
		// A passing run's count line sheds what the stored copy holds.
		summary, _ = compressor.ShortenPass(summary)
	}
	if !noFoldStored[family] {
		summary = foldStored(summary)
	}
	if len(raw) > len(out) && len(summary)+len(MarkerWithID(len(raw), len(summary), longestHintID)) >= len(raw) {
		return out
	}
	id, ok := keep(append([]byte(nil), raw...))
	if !ok {
		return out
	}
	withID := append(append([]byte{}, summary...), MarkerWithID(len(raw), len(summary), id)...)
	if len(raw) > len(out) && len(withID) >= len(raw) {
		return out
	}
	return withID
}

// foldStored cuts runs of same-shape lines (compressor.FoldRepeats) from text
// whose raw output is already stored, so the cut lines stay retrievable. Text
// it cannot shorten comes back unchanged.
func foldStored(text []byte) []byte {
	r := compressor.FoldRepeats(text)
	if !r.Applied || len(r.Output) >= len(text) {
		return text
	}
	return r.Output
}

// keepUncompacted handles a clean run of an allowlisted family that the
// compressor chain kept raw: with Keep set, its same-shape line runs are
// folded once the raw output is stored. It reports false, and the caller
// replays the raw output, when the run failed, wrote to stderr, has nothing
// to fold or could not be stored. A panic in Keep counts as false. A file read
// is never folded this way: its lines are the file's, not a log's repeats.
// File listings under 100 lines (find, ls) are also preserved without folding.
func keepUncompacted(keep func(raw []byte) (string, bool), raw []byte, exitCode int, family Family, wroteStderr bool) (res []byte, ok bool) {
	defer func() {
		if recover() != nil {
			res, ok = nil, false
		}
	}()
	if keep == nil || exitCode != 0 || wroteStderr || !compactibleFamily(family) || family == FamilyFileRead || noFoldStored[family] {
		return nil, false
	}
	if (family == FamilyFind || family == FamilyLs) && bytes.Count(raw, []byte("\n")) <= 100 {
		return nil, false
	}
	summary := foldStored(raw)
	if len(summary) == len(raw) || len(summary)+len(MarkerWithID(len(raw), len(summary), "000000000000")) >= len(raw) {
		return nil, false
	}
	id, stored := keep(append([]byte(nil), raw...))
	if !stored {
		return nil, false
	}
	// The guard above sized the marker with a bare id; a session adds to it, so
	// measure the real output: it is never as long as the raw one.
	withID := append(append([]byte{}, summary...), MarkerWithID(len(raw), len(summary), id)...)
	if len(withID) >= len(raw) {
		return nil, false
	}
	return withID, true
}

// keeper picks the storage port for a finished run: Keep for every run, else
// KeepFailed for a run that exited non-zero. A family in rawStoreRefused (an
// HTTP response may carry Set-Cookie) gets no storage port at all.
func (g *gate) keeper(exitCode int, family Family) func(raw []byte) (string, bool) {
	if rawStoreRefused[family] {
		return nil
	}
	if g.keep != nil || exitCode == 0 {
		return g.keep
	}
	return g.keepFailed
}
