// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// File is one session log List found: its path (in memory only, never stored),
// last modification and size.
type File struct {
	Path string
	Mod  time.Time
	Size int64
}

// List returns the *.jsonl files under root whose mtime is at or after since,
// newest first. The root is resolved first, so a log directory that is a
// symlink is listed like a real one. A missing root lists nothing.
func List(root string, since time.Time) []File {
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	var files []File
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".jsonl") {
			return nil
		}
		info, ierr := d.Info()
		if ierr == nil && !info.ModTime().Before(since) {
			files = append(files, File{Path: p, Mod: info.ModTime(), Size: info.Size()})
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].Mod.After(files[j].Mod) })
	return files
}

// Collect reads the newest *.jsonl files under root whose mtime is at or after
// since, newest first, through read (which says false to skip a file). It stops
// once limit sessions are kept and reports truncated when the deadline cut the
// walk short. A zero deadline means none. nread counts the files read.
func Collect(root string, since time.Time, limit int, deadline time.Time, read func(path string) (Session, bool)) (got []Session, nread int, truncated bool) {
	for _, f := range List(root, since) {
		if limit > 0 && len(got) >= limit {
			break
		}
		if !deadline.IsZero() && time.Now().After(deadline) {
			return got, nread, true
		}
		nread++
		if s, ok := read(f.Path); ok {
			got = append(got, s)
		}
	}
	return got, nread, false
}
