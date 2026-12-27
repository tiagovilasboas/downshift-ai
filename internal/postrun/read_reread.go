// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

// Observation only: how often a read hits a file that changed since the
// session's previous read of it, and what a diff would have cost. Nothing here
// changes a result, a note or a record; it reads what the read dedup, the read
// cuts and the CCR store already keep.

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

const (
	// rereadMaxBytes and readDedupMaxLines bound each side of a diff estimate.
	rereadMaxBytes = 256 << 10
	// ccrIDLen is the length of a CCR id: that many leading hex characters of
	// the sha256 of the stored text, so a span's content hash names its copy.
	ccrIDLen = 12
)

// Reread is what ObserveReread found about one read: whether it is a re-read
// of a changed file, and what Measure needs to size the diff. Memory only.
type Reread struct {
	changed bool
	// prevHash is the content hash of the previous read of the same range, ""
	// when the session holds no full text of it (another range, a cut read).
	prevHash, cur string
}

// RereadSize is the two numbers the exec row keeps of a changed-file re-read.
type RereadSize struct {
	// Bytes is what this read delivered (measured), 0 when the read is not a
	// re-read of a changed file.
	Bytes int64
	// DiffBytes is what a unified diff would have taken, never more than Bytes
	// (estimated); 0 when it could not be computed.
	DiffBytes int64
}

// ObserveReread compares a finished read with the session's records of the same
// file. It must run before Compact, which rewrites those records. A read that
// would leave no record of its own is not observed, so one change is never
// counted twice. Any failure observes nothing.
func ObserveReread(in hookport.ToolOutput, o Options) (seen Reread) {
	defer func() {
		if recover() != nil {
			seen = Reread{}
		}
	}()
	sess := seenSession(o, in.Session)
	if in.Category != core.CategoryRead || in.Opaque || !in.HasContent || sess == "" ||
		len(in.Content) < readDedupMinBytes || !o.Balanced || o.Keep == nil {
		return Reread{}
	}
	path, offset, limit, ok := parseReadInput(in.ToolInput)
	if !ok {
		return Reread{}
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return Reread{}
	}
	now := time.Now()
	spans, spansHit := rereadRecord(readDedupSubdir, sess+agentScope(o.Agent)+contextScope(sess), path, readDedupTTL, now)
	cuts, cutHit := rereadRecord(readCutSubdir, sess+agentScope(o.Agent), path, readCutTTL, now)
	switch {
	case cutHit && cuts.Cut != nil && (!spansHit || cuts.At > spans.At):
		// Same window as the other reads. The record is loaded with its own
		// TTL, so observing never drops a cut that netting still needs.
		if now.Sub(time.Unix(0, cuts.At)) > readDedupTTL {
			return Reread{}
		}
		// The model got that read cut: no full text to diff against.
		if cutFileUnchanged(path, cuts.Cut) || (cuts.Cut.Hash == "" && cuts.Cut.Size == info.Size()) {
			return Reread{}
		}
		seen.changed = true
	case spansHit:
		seen.changed, seen.prevHash = changedSinceSpans(spans, in.Content, offset, limit, info, now)
	}
	if !seen.changed || !leavesRecord(in) {
		return Reread{}
	}
	seen.cur = in.Content
	return seen
}

func rereadRecord(subdir, session, path string, ttl time.Duration, now time.Time) (readSnapshot, bool) {
	dir, err := paths.Join(subdir)
	if err != nil {
		return readSnapshot{}, false
	}
	return readDedupSnapshot(dedupKeyPath(dir, session, path, 0, 0), ttl, now)
}

// changedSinceSpans reports whether the file changed since the recorded reads,
// and the content hash of the previous read of this same range. A touched file
// with no overlapping line to compare is not called changed.
func changedSinceSpans(snap readSnapshot, content string, offset, limit int, info os.FileInfo, now time.Time) (bool, string) {
	var live []readSpan
	for _, s := range snap.Spans {
		if age := now.Sub(time.Unix(0, s.At)); s.At > 0 && age >= 0 && age <= readDedupTTL {
			live = append(live, s)
		}
	}
	if len(live) == 0 {
		return false, ""
	}
	hash := textHash(content)
	for _, s := range live {
		if s.Offset == offset && s.Limit == limit {
			if s.ContentHash == "" || s.ContentHash == hash {
				return false, ""
			}
			return true, s.ContentHash
		}
	}
	if len(content) <= rereadMaxBytes {
		_, _, hit, stale := matchReadSpan(live, buildReadSpan(offset, limit, content, now))
		if hit {
			return false, "" // the lines asked for are the ones already read
		}
		if stale {
			return true, ""
		}
	}
	return snap.Size != info.Size(), ""
}

// leavesRecord reports whether Compact will record this read: a read within
// the cut threshold in the dedup store, a larger one only when it can be cut.
func leavesRecord(in hookport.ToolOutput) bool {
	threshold, head, tail := readCutLimits(in.ToolInput)
	if len(in.Content) <= threshold {
		return true
	}
	spans := splitLineSpans(in.Content)
	h, t := pickHeadTail(spans, head, tail)
	return h > 0 && t > 0 && h+t < len(spans)
}

// textHash is the full hash a readSpan stores (ContentHash).
func textHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// Measure sizes the re-read: delivered is the bytes the model got from this
// read, load returns a CCR entry by id. A missing, redacted or oversized
// previous text leaves the diff size unknown.
func (r Reread) Measure(load func(id string) ([]byte, bool), delivered int64) (size RereadSize) {
	defer func() {
		if recover() != nil {
			size.DiffBytes = 0
		}
	}()
	if !r.changed || delivered <= 0 {
		return RereadSize{}
	}
	size.Bytes = delivered
	if load == nil || len(r.prevHash) < ccrIDLen || tooLargeToDiff(r.cur) {
		return size
	}
	old, ok := load(r.prevHash[:ccrIDLen])
	if !ok || textHash(string(old)) != r.prevHash || tooLargeToDiff(string(old)) {
		return size
	}
	size.DiffBytes = min(unifiedDiffSize(string(old), r.cur), delivered)
	return size
}

func tooLargeToDiff(s string) bool {
	return len(s) > rereadMaxBytes || strings.Count(s, "\n") >= readDedupMaxLines
}
