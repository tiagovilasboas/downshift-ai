// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

const (
	// readCutSubdir holds one record per (session, agent, file) of the last
	// Read middle-cut, apart from the read-dedup records so the 10-minute
	// dedup window does not drop it.
	readCutSubdir = "read-cuts"
	// readCutTTL is how long a cut stays nettable: no harness tells the hook
	// when a session ends, so the record outlives any working session (a
	// resumed one included) and the file count cap (readDedupMaxFiles, oldest
	// first) bounds the store. Each record is a few hundred bytes.
	readCutTTL = 30 * 24 * time.Hour
	// readCutHashMax is the largest file whose content is hashed to tell a
	// touched-but-unchanged file from a changed one; above it a changed mtime
	// alone stops the netting.
	readCutHashMax = 8 << 20
)

// readCut is what the read-cuts record of a file remembers about its last
// middle-cut, so a later Read(offset, limit) of the omitted lines can be netted
// against the cut as `downshift retrieve` is. File line numbers and a content
// hash, no content, no path (the record is keyed by a hash of session and path).
type readCut struct {
	ID      string `json:"id"`
	First   int    `json:"first"` // first omitted file line
	Last    int    `json:"last"`  // last omitted file line
	Omitted int64  `json:"omitted"`
	Netted  int64  `json:"netted"`
	MTime   int64  `json:"mtime"`
	Size    int64  `json:"size"`
	Hash    string `json:"hash,omitempty"` // sha256 of the file at the cut, "" above readCutHashMax
	At      int64  `json:"at"`
}

// recordReadCut stores the range a Read cut omitted in the file's read-cuts
// record, replacing an earlier cut of the same file. Any failure records
// nothing.
func recordReadCut(in hookport.ToolOutput, o Options, id string, headCount, tailCount int, spans []lineSpan) {
	defer func() { _ = recover() }()
	sess := seenSession(o, in.Session)
	path, offset, _, ok := parseReadInput(in.ToolInput)
	if !ok || sess == "" {
		return
	}
	dir, err := paths.Join(readCutSubdir)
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
		Hash: fileContentHash(path, info.Size()),
	}
	key := dedupKeyPath(dir, sess+agentScope(o.Agent), path, 0, 0)
	writeDedupSnapshot(key, readSnapshot{MTime: cut.MTime, Size: cut.Size, At: cut.At, Cut: cut}, now)
	pruneDedupDir(dir, key, readCutTTL, now)
}

// netReadBack records, through the retrieval log `downshift retrieve` writes,
// the bytes a Read(offset, limit) delivered from the range an earlier cut of
// the same file omitted in this session, however long ago, while the file is
// unchanged (same size, and same mtime or same content hash). The delivered bytes are apportioned by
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
	dir, err := paths.Join(readCutSubdir)
	if err != nil {
		return
	}
	now := time.Now()
	key := dedupKeyPath(dir, sess+agentScope(o.Agent), path, 0, 0)
	snap, hit := readDedupSnapshot(key, readCutTTL, now)
	if !hit || snap.Cut == nil || snap.Cut.Netted >= snap.Cut.Omitted {
		return
	}
	cut := snap.Cut
	if !cutFileUnchanged(path, cut) {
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

// cutFileUnchanged reports whether the file still holds the text the cut was
// taken from: same size, and same mtime or (a touched file) same content hash.
func cutFileUnchanged(path string, cut *readCut) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || info.Size() != cut.Size {
		return false
	}
	if info.ModTime().UnixNano() == cut.MTime {
		return true
	}
	return cut.Hash != "" && fileContentHash(path, info.Size()) == cut.Hash
}

// fileContentHash is the hex sha256 of a file's bytes, "" when the file is
// larger than readCutHashMax or cannot be read. Only the hash is ever stored.
func fileContentHash(path string, size int64) string {
	if size > readCutHashMax {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, readCutHashMax+1)); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}
