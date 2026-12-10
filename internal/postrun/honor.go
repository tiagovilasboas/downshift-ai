// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// HonorRow is the part of one post-run exec row the honor check joins on: the
// CCR id it kept ("" when raw output was not stored), the bytes it emitted to
// the model and when it was logged (zero when unknown).
type HonorRow struct {
	KeptID string
	// ToolUse is the hashed harness tool-call id; it joins a row with no kept
	// id to the transcript's result of that call.
	ToolUse      string
	EmittedBytes int64
	// RawBytes is the output before the cut (0 when unknown).
	RawBytes int64
	// BaselineBytes is what the harness would have shown of RawBytes with no
	// cut (its own cap applied; execwrap.Event.BaselineBytes), 0 when unknown.
	// A result that was not replaced is about this long, so a decorated match
	// must sit closer to the emitted size than to it (takeResult). It is never
	// above RawBytes.
	BaselineBytes int64
	// Session is the row's hashed session; empty when unknown.
	Session string
	At      time.Time
}

// HonorCounts says, per row, whether the harness showed the model the replaced
// output. Counts only: no text, id or path.
type HonorCounts struct {
	Honored    int // a transcript result names the id and has the emitted length
	NotFound   int // transcripts were read and none names the id
	Mismatch   int // a result names the id, but never at the emitted length
	Unverified int // no join key (no kept id) or no transcript to read
}

// Total is the number of rows classified.
func (c HonorCounts) Total() int { return c.Honored + c.NotFound + c.Mismatch + c.Unverified }

// Add returns the sum of c and o.
func (c HonorCounts) Add(o HonorCounts) HonorCounts {
	return HonorCounts{
		Honored:    c.Honored + o.Honored,
		NotFound:   c.NotFound + o.NotFound,
		Mismatch:   c.Mismatch + o.Mismatch,
		Unverified: c.Unverified + o.Unverified,
	}
}

// ClassifyHonor joins rows to the tool results read returns, in row order.
//
// A row is honored when a transcript result names its kept id and has the
// emitted length, or one byte less (a transcript drops one trailing newline),
// or a decorated length closer to the emitted size than to the uncut one (see
// takeResult). The id alone proves nothing: the pre-run wrapper prints the same retrieve
// hint, so the length has to agree too. Each result honors at most one row:
// two rows that kept the same output need two results. A row takes the one-byte
// shorter result first (the usual shape), then the exact length; when lengths
// collide, the earlier row wins and a later one finds the result used.
//
// A row is unverified, never failed, when it has no kept id or no emitted
// bytes, when there is no reader or no readable transcript, when it was logged
// before the read's coverage, and, when the read was cut short by a cap, when
// its id is simply not found.
func ClassifyHonor(rows []HonorRow, read hookport.ReadToolResultsFunc) HonorCounts {
	var out HonorCounts
	for _, v := range HonorVerdicts(rows, read) {
		switch v {
		case VerdictHonored:
			out.Honored++
		case VerdictNotFound:
			out.NotFound++
		case VerdictMismatch:
			out.Mismatch++
		default:
			out.Unverified++
		}
	}
	return out
}

// Verdicts of one row, the per-row form of HonorCounts.
const (
	VerdictHonored    = "honored"
	VerdictNotFound   = "not_found"
	VerdictMismatch   = "mismatch"
	VerdictUnverified = "unverified"
	// VerdictNoTranscript is an unverified row with a join key whose session
	// transcript could not be read: none on this machine, none readable, or
	// the harness exposes none.
	VerdictNoTranscript = "no_transcript"
)

// HonorVerdicts is ClassifyHonor row by row: the verdict of rows[i] is the
// i-th element. One call makes one read, however many rows it classifies.
func HonorVerdicts(rows []HonorRow, read hookport.ReadToolResultsFunc) []string {
	out := make([]string, 0, len(rows))
	var ids []string
	seen := map[string]bool{}
	for _, r := range rows {
		if k := joinKey(r); verifiable(r) && !seen[k] {
			seen[k] = true
			ids = append(ids, k)
		}
	}
	var res hookport.ToolResults
	if read != nil && len(ids) > 0 {
		res = read(ids)
	}
	avail := map[string]map[int]int{}
	for _, s := range res.Samples {
		if avail[s.ID] == nil {
			avail[s.ID] = map[int]int{}
		}
		avail[s.ID][s.Bytes] += max(s.Count, 1)
	}
	covered := sessionSet(res.Sessions)
	for _, r := range rows {
		switch {
		case !verifiable(r):
			out = append(out, VerdictUnverified)
		case !res.Readable || unreadSession(r, covered):
			out = append(out, VerdictNoTranscript)
		case outsideCoverage(r, res):
			out = append(out, VerdictUnverified)
		case takeResult(avail[joinKey(r)], r):
			out = append(out, VerdictHonored)
		case len(avail[joinKey(r)]) > 0:
			out = append(out, VerdictMismatch)
		case res.Truncated:
			out = append(out, VerdictUnverified)
		default:
			out = append(out, VerdictNotFound)
		}
	}
	return out
}

// verifiable reports whether a row has a join key and a length to join on.
// sessionSet is the set of sessions a read covered; nil when the reader does not
// say, so every row stays judged by coverage alone.
func sessionSet(ids []string) map[string]bool {
	if len(ids) == 0 {
		return nil
	}
	m := make(map[string]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}
	return m
}

// unreadSession reports whether row r belongs to a session whose transcript the
// read did not cover (deleted, elsewhere, or outside the window): such a row
// can only be unverified.
func unreadSession(r HonorRow, read map[string]bool) bool {
	return read != nil && r.Session != "" && !read[r.Session]
}

func verifiable(r HonorRow) bool { return joinKey(r) != "" && r.EmittedBytes > 0 }

// joinKey is what a row is looked up by in the transcript: its kept id, else
// the hashed tool-call id of its call.
func joinKey(r HonorRow) string {
	if r.KeptID != "" {
		return r.KeptID
	}
	return r.ToolUse
}

// outsideCoverage reports whether the read cannot have seen row r.
func outsideCoverage(r HonorRow, res hookport.ToolResults) bool {
	return !res.Since.IsZero() && (r.At.IsZero() || r.At.Before(res.Since))
}

// decorationSlack is the most bytes a harness may add around a cut it
// delivered: Claude Code numbers the lines of a Read result and appends system
// reminders (measured: +4 to about +590 bytes).
const decorationSlack = 1024

// takeResult uses up one result of emitted-1 bytes, else one of emitted bytes,
// else the shortest decorated one: longer than emitted by at most
// decorationSlack and by less than half the cut, where the cut is uncut minus
// emitted and uncut is what the model would have received with no cut
// (BaselineBytes, else RawBytes). It reports whether it found one.
//
// Transcripts hold only lengths, never the emitted text, so a size window is
// unavoidable for a decorated result. A result that was not replaced is about
// uncut bytes long (more when the harness decorates it too), so it can pass
// only by being closer to the cut than to the uncut output; the half-cut bound
// keeps every such result out however close the two sizes are. With no uncut
// size there is no cut to bound by, so only the exact lengths count.
func takeResult(byLen map[int]int, r HonorRow) bool {
	emitted, uncut := r.EmittedBytes, r.RawBytes
	if r.BaselineBytes > 0 {
		uncut = r.BaselineBytes
	}
	for _, n := range []int{int(emitted) - 1, int(emitted)} {
		if byLen[n] > 0 {
			byLen[n]--
			return true
		}
	}
	slack := min(decorationSlack, (uncut-emitted-1)/2)
	best := -1
	for n, c := range byLen {
		if c <= 0 || int64(n) <= emitted || int64(n) > emitted+slack {
			continue
		}
		if best < 0 || n < best {
			best = n
		}
	}
	if best < 0 {
		return false
	}
	byLen[best]--
	return true
}
