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
	var live []item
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
		}
	}
	if len(live) <= readDedupMaxFiles {
		return
	}
	sort.Slice(live, func(i, j int) bool { return live[i].mtime.Before(live[j].mtime) })
	for i := 0; i < len(live)-readDedupMaxFiles; i++ {
		if live[i].path != keepPath {
			_ = os.Remove(live[i].path)
		}
	}
}
