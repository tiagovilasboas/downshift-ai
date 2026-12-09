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

// Collect reads the newest *.jsonl files under root whose mtime is at or after
// since, newest first, through read (which says false to skip a file). It stops
// once limit sessions are kept and reports truncated when the deadline cut the
// walk short. A zero deadline means none. nread counts the files read.
func Collect(root string, since time.Time, limit int, deadline time.Time, read func(path string) (Session, bool)) (got []Session, nread int, truncated bool) {
	type file struct {
		path string
		mod  time.Time
	}
	var files []file
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".jsonl") {
			return nil
		}
		info, ierr := d.Info()
		if ierr == nil && !info.ModTime().Before(since) {
			files = append(files, file{path: p, mod: info.ModTime()})
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].mod.After(files[j].mod) })
	for _, f := range files {
		if limit > 0 && len(got) >= limit {
			break
		}
		if !deadline.IsZero() && time.Now().After(deadline) {
			return got, nread, true
		}
		nread++
		if s, ok := read(f.path); ok {
			got = append(got, s)
		}
	}
	return got, nread, false
}
