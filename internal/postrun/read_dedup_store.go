// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func readDedupSnapshot(path string, ttl time.Duration, now time.Time) (readSnapshot, bool) {
	if _, err := paths.RegularFile(path); err != nil {
		return readSnapshot{}, false
	}
	data, err := os.ReadFile(path)
	var snap readSnapshot
	if err != nil || json.Unmarshal(data, &snap) != nil || snap.Size < 0 || snap.At <= 0 {
		return readSnapshot{}, false
	}
	if age := now.Sub(time.Unix(0, snap.At)); age < 0 || (ttl > 0 && age > ttl) {
		_ = os.Remove(path)
		return readSnapshot{}, false
	}
	return snap, true
}

func writeDedupSnapshot(path string, snap readSnapshot, now time.Time) {
	writeJSONFile(path, snap, now)
}

// writeJSONFile writes v as JSON to path through a temp file and a rename, in a
// private directory, and sets its mtime to now. Any failure writes nothing.
func writeJSONFile(path string, v any, now time.Time) {
	dir := filepath.Dir(path)
	data, err := json.Marshal(v)
	if err != nil || paths.PrivateDir(dir) != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".dedup-*.tmp")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(data)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Chmod(tmpName, paths.FilePerm)
	}
	if werr == nil {
		werr = os.Rename(tmpName, path)
	}
	if werr != nil {
		_ = os.Remove(tmpName)
		return
	}
	_ = os.Chtimes(path, now, now)
}

func pruneDedupDir(dir, keepPath string, ttl time.Duration, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type item struct {
		path  string
		mtime time.Time
	}
	var live, locks []item
	for _, e := range entries {
		name := e.Name()
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		p := filepath.Join(dir, name)
		if (strings.HasPrefix(name, ".dedup-") && now.Sub(info.ModTime()) > readDedupTempAge) ||
			(strings.HasSuffix(name, ".json") && p != keepPath && ttl > 0 && now.Sub(info.ModTime()) > ttl) {
			_ = os.Remove(p)
			continue
		}
		if strings.HasSuffix(name, ".json") {
			live = append(live, item{path: p, mtime: info.ModTime()})
		} else if strings.HasSuffix(name, ".json.lock") && p != keepPath+".lock" {
			locks = append(locks, item{path: p, mtime: info.ModTime()})
		}
	}
	if len(live) > readDedupMaxFiles {
		sort.Slice(live, func(i, j int) bool { return live[i].mtime.Before(live[j].mtime) })
		for i := 0; i < len(live)-readDedupMaxFiles; i++ {
			if live[i].path != keepPath {
				_ = os.Remove(live[i].path)
			}
		}
	}
	for _, l := range locks {
		pruneLockFile(l.path, l.mtime, ttl, now)
	}
}

// pruneLockFile removes a "<record>.json.lock" left behind by
// telemetry.LockFile (on Unix the flock file stays after Unlock) once it is
// orphaned: its record is gone AND the lock file is older than ttl. Removing a
// lock file another process holds would break mutual exclusion (the next
// locker would create a new inode and lock that), so the age bound is what
// keeps a held lock safe: updateReopen touches the lock file each time it
// acquires it, so its mtime is its last use, and a lock unused for a whole
// TTL (days) is not held. A record that still exists keeps its lock file.
func pruneLockFile(path string, mtime time.Time, ttl time.Duration, now time.Time) {
	if ttl <= 0 || now.Sub(mtime) <= ttl {
		return
	}
	if _, err := os.Lstat(strings.TrimSuffix(path, ".lock")); !os.IsNotExist(err) {
		return
	}
	_ = os.Remove(path)
}
