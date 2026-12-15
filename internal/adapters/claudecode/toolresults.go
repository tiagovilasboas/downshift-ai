// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// Bounds of the transcript read behind the post-run honor check. The most
// recent files are read first, and only the tail of each: the rows being
// checked are recent. Whatever a bound leaves out is reported as truncation
// and as the start of the coverage, so the shared check calls those rows
// unverified.
const (
	maxToolResultFiles      = 60
	maxToolResultFileBytes  = 8 << 20
	maxToolResultTotalBytes = 64 << 20
	toolResultTimeout       = 3 * time.Second
)

// readLimits bounds one read of the transcript directory.
type readLimits struct {
	maxFiles      int
	maxFileBytes  int64
	maxTotalBytes int64
	// timeout is checked before each file, not inside one: a file is at most
	// maxFileBytes, so the read overshoots by one file at most.
	timeout time.Duration
	now     func() time.Time // nil means time.Now
	// modifiedSince skips files last modified before it; zero reads all.
	modifiedSince time.Time
	// hashID hashes a tool_use_id like an exec row; nil matches none.
	hashID func(string) string
}

// ReadToolResults is Claude Code's hookport.ReadToolResultsFunc: it looks for
// ids in the tool results the model received, as the session transcripts under
// ~/.claude/projects record them. Offline, in memory, bounded; it keeps no
// text and no path, and any failure reports an unreadable result.
//
// Known limits, all conservative: a result the harness spilled to a file, an
// image block, or text that is not valid UTF-8 can make a row read as
// mismatch or not found though the model got it.
//
// opts widens or narrows the hook-time bounds; a zero field keeps its default.
func ReadToolResults(ids []string, opts hookport.ReadOptions) hookport.ToolResults {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return hookport.ToolResults{}
	}
	return readToolResultsIn(WithRoots(TranscriptRoots(home, os.Getenv), opts.Roots), ids, limitsOf(opts))
}

// limitsOf lays the caller's options over the hook-time defaults.
func limitsOf(o hookport.ReadOptions) readLimits {
	lim := readLimits{
		maxFiles:      maxToolResultFiles,
		maxFileBytes:  maxToolResultFileBytes,
		maxTotalBytes: maxToolResultTotalBytes,
		timeout:       toolResultTimeout,
		modifiedSince: o.ModifiedSince,
		hashID:        o.HashID,
	}
	if o.MaxFiles > 0 {
		lim.maxFiles = o.MaxFiles
	}
	if o.MaxFileBytes > 0 {
		lim.maxFileBytes = o.MaxFileBytes
	}
	if o.MaxTotalBytes > 0 {
		lim.maxTotalBytes = o.MaxTotalBytes
	}
	if o.Timeout > 0 {
		lim.timeout = o.Timeout
	}
	return lim
}

// hasWantedToolUse reports whether a wanted tool-call id is a tool_use_id on
// the raw line.
func (a *resultAccumulator) hasWantedToolUse(s string) bool {
	if a.hash == nil {
		return false
	}
	const key = `"tool_use_id":"`
	for {
		i := strings.Index(s, key)
		if i < 0 {
			return false
		}
		s = s[i+len(key):]
		j := strings.IndexByte(s, '"')
		if j < 0 {
			return false
		}
		if _, ok := a.want[a.hash(s[:j])]; ok {
			return true
		}
	}
}

// addToolUse counts a result by its hashed call id when that id is wanted. A
// call counts once, so a transcript that repeats another's history adds
// nothing.
func (a *resultAccumulator) addToolUse(useID, text string) {
	if a.hash == nil || useID == "" {
		return
	}
	h := a.hash(useID)
	if _, ok := a.want[h]; !ok || h == "" {
		return
	}
	if _, dup := a.seen["tu:"+h]; dup {
		return
	}
	a.seen["tu:"+h] = struct{}{}
	if a.counts[h] == nil {
		a.counts[h] = map[int]int{}
	}
	a.counts[h][len(text)]++
}

type transcriptFile struct {
	path  string
	mtime time.Time
}

// readToolResultsIn scans the transcripts under every root, newest first. Coverage:
// Since is the later of the oldest line read and the newest moment a skipped
// or cut-off part may hold (a skipped file's mtime, a tail-cut file's first
// line read). A row before Since is outside what the read saw.
func readToolResultsIn(roots []string, ids []string, lim readLimits) hookport.ToolResults {
	if len(ids) == 0 {
		return hookport.ToolResults{}
	}
	now := lim.now
	if now == nil {
		now = time.Now
	}
	deadline := now().Add(lim.timeout)
	files, listReason := listAllTranscripts(roots)
	if !lim.modifiedSince.IsZero() {
		kept := files[:0]
		for _, f := range files { // newest first, so the rest is older
			if f.mtime.Before(lim.modifiedSince) {
				break
			}
			kept = append(kept, f)
		}
		files = kept
	}
	acc := newResultAccumulator(ids, lim.hashID)
	budget := lim.maxTotalBytes
	var res hookport.ToolResults
	var oldest, gap time.Time // oldest line read; newest moment left unread
	for i, f := range files {
		if reason := stopReason(i, lim, budget, now, deadline); reason != "" {
			res.Truncated = true
			gap = laterOf(gap, f.mtime) // files are newest first
			res.FilesUnread += len(files) - i
			res.UnreadReason = firstReason(res.UnreadReason, reason)
			break
		}
		scan := acc.scanFile(f.path, min(lim.maxFileBytes, budget))
		if !scan.ok { // unreadable: what it holds is unseen
			res.Truncated = true
			gap = laterOf(gap, f.mtime)
			res.FilesUnread++
			res.UnreadReason = firstReason(res.UnreadReason, "unreadable")
			continue
		}
		res.Readable = true
		res.Sessions = append(res.Sessions, transcriptSession(f.path))
		budget -= scan.read
		first := scan.firstStamp
		if first.IsZero() {
			first = f.mtime
		}
		if oldest.IsZero() || first.Before(oldest) {
			oldest = first
		}
		if scan.cut {
			res.Truncated = true
			gap = laterOf(gap, first)
		}
	}
	if !res.Readable {
		// Nothing was read: say why, so the shared check reports the harness
		// unread instead of judging every row against an empty read.
		reason := firstReason(listReason, res.UnreadReason)
		if reason == "" {
			reason = "no transcript files"
		}
		return hookport.ToolResults{FilesUnread: res.FilesUnread, UnreadReason: reason}
	}
	res.Truncated = res.Truncated || acc.truncated
	res.Since = laterOf(oldest, gap)
	res.Samples = acc.samples()
	return res
}

// stopReason says why the read stops before file i, or "" to go on.
func stopReason(i int, lim readLimits, budget int64, now func() time.Time, deadline time.Time) string {
	switch {
	case i >= lim.maxFiles:
		return "file cap"
	case budget <= 0:
		return "byte cap"
	case !now().Before(deadline):
		return "deadline"
	}
	return ""
}

func firstReason(have, next string) string {
	if have != "" {
		return have
	}
	return next
}

func laterOf(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// listTranscripts returns the regular .jsonl files under root, newest first,
// and why none could be listed ("" when the root was walked). The root is
// resolved first, so a projects directory that is a symlink is read like a
// real one. A file it cannot see is skipped.
func listTranscripts(root string) ([]transcriptFile, string) {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, "no transcript directory"
		}
		return nil, "transcript directory unreadable"
	}
	var files []transcriptFile
	reason := ""
	_ = filepath.WalkDir(resolved, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == resolved {
				reason = "transcript directory unreadable"
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() || filepath.Ext(p) != ".jsonl" {
			return nil
		}
		if info, ierr := d.Info(); ierr == nil {
			files = append(files, transcriptFile{p, info.ModTime()})
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].mtime.After(files[j].mtime) })
	return files, reason
}

// transcriptSession is the session a transcript file belongs to: its base name
// for a session log, the parent session directory for a subagent log
// (<session>/subagents/agent-*.jsonl).
func transcriptSession(path string) string {
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "subagents" {
		return filepath.Base(filepath.Dir(dir))
	}
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}
