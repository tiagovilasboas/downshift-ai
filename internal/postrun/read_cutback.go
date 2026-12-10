// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// readCut is what the read-dedup record of a file remembers about its last
// middle-cut, so a later Read(offset, limit) of the omitted lines can be netted
// against the cut as `downshift retrieve` is. File line numbers, no content, no
// path (the record is keyed by a hash of session and path, as before).
type readCut struct {
	ID      string `json:"id"`
	First   int    `json:"first"` // first omitted file line
	Last    int    `json:"last"`  // last omitted file line
	Omitted int64  `json:"omitted"`
	Netted  int64  `json:"netted"`
	MTime   int64  `json:"mtime"`
	Size    int64  `json:"size"`
	At      int64  `json:"at"`
}

// recordReadCut stores the range a Read cut omitted next to the file's
// read-dedup record. Any failure records nothing.
func recordReadCut(in hookport.ToolOutput, o Options, id string, headCount, tailCount int, spans []lineSpan) {
	defer func() { _ = recover() }()
	sess := seenSession(o, in.Session)
	path, offset, _, ok := parseReadInput(in.ToolInput)
	if !ok || sess == "" {
		return
	}
	dir, err := paths.Join(readDedupSubdir)
	if err != nil {
		return
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return
	}
	start := max(offset, 1)
	tailIdx := len(spans) - tailCount
	now := time.Now()
	cut := &readCut{
		ID: id, First: start + headCount, Last: start + tailIdx - 1,
		Omitted: int64(spans[tailIdx].start - spans[headCount].start),
		MTime:   info.ModTime().UnixNano(), Size: info.Size(), At: now.UnixNano(),
	}
	key := dedupKeyPath(dir, sess+agentScope(o.Agent), path, 0, 0)
	snap := readSnapshot{MTime: cut.MTime, Size: cut.Size}
	if prev, hit := readDedupSnapshot(key, readDedupTTL, now); hit && prev.MTime == cut.MTime && prev.Size == cut.Size {
		snap = prev
	}
	snap.At, snap.Cut = cut.At, cut
	writeDedupSnapshot(key, snap, now)
}

// netReadBack records, through the retrieval log `downshift retrieve` writes,
// the bytes a Read(offset, limit) delivered from the range an earlier cut of
// the same file omitted in this session. The delivered bytes are apportioned by
// line count to the lines inside the omitted range (the store knows the range,
// not each line's size) and the running total is capped at the cut's omitted
// bytes, so the netting never exceeds what the cut saved. Fail open: any error
// leaves the Read untouched and records nothing.
func netReadBack(in hookport.ToolOutput, o Options) {
	defer func() { _ = recover() }()
	path, offset, limit, ok := parseReadInput(in.ToolInput)
	sess := seenSession(o, in.Session)
	if !ok || sess == "" || (offset <= 0 && limit <= 0) || in.Content == "" {
		return
	}
	dir, err := paths.Join(readDedupSubdir)
	if err != nil {
		return
	}
	now := time.Now()
	key := dedupKeyPath(dir, sess+agentScope(o.Agent), path, 0, 0)
	snap, hit := readDedupSnapshot(key, readDedupTTL, now)
	if !hit || snap.Cut == nil {
		return
	}
	cut := snap.Cut
	if age := now.Sub(time.Unix(0, cut.At)); age < 0 || age > readDedupTTL || cut.Netted >= cut.Omitted {
		return
	}
	info, err := os.Stat(path)
	if err != nil || info.ModTime().UnixNano() != cut.MTime || info.Size() != cut.Size {
		return
	}
	lines := countLines(in.Content)
	start := max(offset, 1)
	overlap := min(start+lines-1, cut.Last) - max(start, cut.First) + 1
	if lines == 0 || overlap <= 0 {
		return
	}
	n := min(int64(len(in.Content))*int64(overlap)/int64(lines), cut.Omitted-cut.Netted)
	if n <= 0 {
		return
	}
	cut.Netted += n
	execwrap.RecordRetrievalMeta(cut.ID, o.Session, int(n), execwrap.RetrievalMeta{Tool: "read", Family: string(FamilyReadTool)}, now)
	writeDedupSnapshot(key, snap, time.Unix(0, snap.At))
}
