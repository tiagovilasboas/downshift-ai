// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

// unusedReaders is how many session logs are read at once. One log can be
// gigabytes long; the others must not wait for it.
const unusedReaders = 4

// contextDirReaders maps HarnessCapabilities.ContextLogFormat to the reader of
// a log's working directory, which stops at the first lines.
var contextDirReaders = map[string]func(string) string{
	"claude-jsonl": claudecode.ReadContextDir,
}

// inDir keeps the logs whose session ran in dir, as given or with links
// resolved. Only the head of each log is read.
func inDir(dir string, logDir func(string) string) func(string) bool {
	want := []string{filepath.Clean(dir)}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		want = append(want, real)
	}
	return func(path string) bool {
		d := logDir(path)
		if d == "" {
			return false
		}
		d = filepath.Clean(d)
		return d == want[0] || d == want[len(want)-1]
	}
}

// collectUnusedSessions returns the newest unusedToolsLimit sessions of the
// logs keep picks (nil: every log). Each read is cached per log, so a run cut
// short by the deadline still brings the next one closer to a full read.
func collectUnusedSessions(harness, root string, read func(string) (fixedcontext.Session, bool), keep func(string) bool, now, deadline time.Time) ([]fixedcontext.Session, bool) {
	disk := loadFixedContextCache()
	defer disk.save(now)
	files := fixedcontext.List(root, now.AddDate(0, 0, -fixedContextDays))
	var got []fixedcontext.Session
	for next := 0; next < len(files) && len(got) < unusedToolsLimit; {
		var batch []fixedcontext.File
		for ; next < len(files) && len(got)+len(batch) < unusedToolsLimit; next++ {
			if keep != nil {
				if time.Now().After(deadline) {
					return got, true
				}
				if !keep(files[next].Path) {
					continue
				}
			}
			batch = append(batch, files[next])
		}
		sessions, truncated := readLogs(harness, disk, batch, read, now, deadline)
		got = append(got, sessions...)
		if truncated {
			return got, true
		}
	}
	return got, false
}

// readLogs reads a batch, cached logs first and the rest unusedReaders at a
// time, and returns the sessions in the batch's order. No read starts after
// the deadline.
func readLogs(harness string, disk *fixedContextCache, batch []fixedcontext.File, read func(string) (fixedcontext.Session, bool), now, deadline time.Time) (got []fixedcontext.Session, truncated bool) {
	type result struct {
		s        fixedcontext.Session
		ok, done bool
	}
	res := make([]result, len(batch))
	todo := make(chan int, len(batch))
	fresh := make([]bool, len(batch))
	for i, f := range batch {
		if e, ok := disk.lookup(harness, f); ok {
			res[i] = result{e.Session, e.OK, true}
			continue
		}
		fresh[i] = true
		todo <- i
	}
	close(todo)
	var wg sync.WaitGroup
	for range min(unusedReaders, len(todo)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range todo {
				if time.Now().After(deadline) {
					return
				}
				s, ok := read(batch[i].Path)
				res[i] = result{s, ok, true}
			}
		}()
	}
	wg.Wait()
	for i, r := range res {
		if !r.done {
			truncated = true
			continue
		}
		if fresh[i] {
			disk.store(harness, batch[i], r.s, r.ok, now)
		}
		if r.ok {
			got = append(got, r.s)
		}
	}
	return got, truncated
}
