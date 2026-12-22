// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package capsule lists, after a harness compacted a session's context, the
// full outputs Downshift cut earlier in that session and still keeps in the
// CCR store, so the agent can read them back with `downshift retrieve <id>`.
// It reads only what Downshift already logs (exec-events.jsonl: CCR id,
// family or program name, exit class, time, hashed session) and the size of
// each stored entry. It stores nothing and never reads command text.
package capsule

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/ccr"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// MaxEntries caps the capsule's list; older stored outputs are left out.
const MaxEntries = 10

// tailWindow is how much of the end of the exec log the build reads. A row is
// a few hundred bytes, so this covers thousands of recent runs while a hook
// stays fast on a log near its rotation size.
const tailWindow = 2 << 20

// Source locates the data the capsule reads: the exec log (its newest rotated
// generation is read too when the current file is short) and the CCR store.
type Source struct {
	EventsPath string
	CCRDir     string
	// TTL is the store's retention: an entry older than it is not listed,
	// because retrieve would report it expired. Zero keeps every entry.
	TTL time.Duration
}

// DefaultSource is the exec log and CCR store under the state directory.
func DefaultSource() (Source, error) {
	events, err := execwrap.EventsPath()
	if err != nil {
		return Source{}, err
	}
	store, err := ccr.Default()
	if err != nil {
		return Source{}, err
	}
	return Source{EventsPath: events, CCRDir: store.Dir, TTL: store.TTL}, nil
}

// Entry is one stored output: its CCR id, the family code or program name
// that produced it (never an argument), its stored size, exit class and time.
type Entry struct {
	ID      string
	Program string
	Bytes   int64
	Exit    string
	At      time.Time
}

// Build returns the session's stored outputs still on disk, newest first, at
// most MaxEntries. session is the hashed session id; an empty one, a missing
// or corrupt log, or a missing store gives none. It never fails: a capsule is
// a hint, and a hook answers without it.
func Build(src Source, session string, now time.Time) []Entry {
	if session == "" {
		return nil
	}
	var out []Entry
	seen := map[string]bool{}
	rows := recentRows(src.EventsPath)
	for i := len(rows) - 1; i >= 0 && len(out) < MaxEntries; i-- {
		ev := rows[i]
		if ev.Session != session || ev.NotARun() {
			continue
		}
		at, err := time.Parse(time.RFC3339, ev.TS)
		if err != nil {
			continue
		}
		for _, id := range append([]string{ev.Kept}, ev.KeptIDs...) {
			if len(out) >= MaxEntries || seen[id] || !ccr.ValidID(id) {
				continue
			}
			seen[id] = true
			size, ok := storedSize(src, id, now)
			if !ok {
				continue
			}
			out = append(out, Entry{ID: id, Program: label(ev), Bytes: size, Exit: ev.ExitClass, At: at})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}

// LatestSession is the hashed session of the newest logged run that kept a
// stored output still on disk and within TTL, or "" when none did. It lets the
// command form pick the current session on a harness that sent no session-start payload.
func LatestSession(src Source, now time.Time) string {
	rows := recentRows(src.EventsPath)
	for i := len(rows) - 1; i >= 0; i-- {
		ev := rows[i]
		if ev.Session == "" || ev.NotARun() {
			continue
		}
		for _, id := range append([]string{ev.Kept}, ev.KeptIDs...) {
			if !ccr.ValidID(id) {
				continue
			}
			if _, ok := storedSize(src, id, now); ok {
				return ev.Session
			}
		}
	}
	return ""
}

// Sessions is the hashed session of each recent logged run, to resolve a prefix.
func Sessions(src Source) []string {
	var out []string
	for _, ev := range recentRows(src.EventsPath) {
		out = append(out, ev.Session)
	}
	return out
}

// storedSize is the size of id's stored file when it is a regular file still
// within the store's TTL.
func storedSize(src Source, id string, now time.Time) (int64, bool) {
	if src.CCRDir == "" {
		return 0, false
	}
	info, err := paths.RegularFile(filepath.Join(src.CCRDir, id+".txt"))
	if err != nil || (src.TTL > 0 && now.Sub(info.ModTime()) > src.TTL) {
		return 0, false
	}
	return info.Size(), true
}

// recentRows parses the last tailWindow bytes of the exec log, oldest first,
// reading the newest rotated generation (<log>.1, execwrap's rotation naming)
// for the remainder when the current file is shorter. Lines that are not records are skipped.
func recentRows(path string) []execwrap.Event {
	if path == "" {
		return nil
	}
	cur := tail(path, tailWindow)
	data := cur
	if len(cur) < tailWindow {
		data = append(tail(path+".1", tailWindow-len(cur)), cur...)
	}
	var rows []execwrap.Event
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		var ev execwrap.Event
		if len(bytes.TrimSpace(line)) > 0 && json.Unmarshal(line, &ev) == nil {
			rows = append(rows, ev)
		}
	}
	return rows
}

// tail returns at most n bytes from the end of path, starting at a line
// boundary; nil when the file cannot be read.
func tail(path string, n int) []byte {
	// Lstat first: opening a FIFO planted in the state dir would block the hook.
	if st, err := os.Lstat(path); err != nil || !st.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || n <= 0 {
		return nil
	}
	start := info.Size() - int64(n)
	if start < 0 {
		start = 0
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(n)))
	if err != nil {
		return nil
	}
	if start > 0 {
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			data = data[i+1:]
		} else {
			return nil
		}
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}
	return data
}
