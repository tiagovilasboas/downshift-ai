// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/session"
)

// EnvPath overrides the cache location (tests and operators).
const EnvPath = "DOWNSHIFT_DISCOVERED"

// Entry is the cached result for one harness.
type Entry struct {
	Source    string    `json:"source"`
	FetchedAt time.Time `json:"fetched_at"`
	Models    []Model   `json:"models"`
	Ranked
}

// File is discovered.json. core reads the `ordered` field of each harness
// with a minimal struct of its own; keep the field names stable.
type File struct {
	Version   int              `json:"version"`
	Harnesses map[string]Entry `json:"harnesses"`
}

// Path is the cache file: $DOWNSHIFT_DISCOVERED or <state dir>/discovered.json.
func Path() (string, error) {
	if p := os.Getenv(EnvPath); p != "" {
		return p, nil
	}
	return paths.Join("discovered.json")
}

// Read loads the cache. A missing or invalid file is an empty cache.
func Read(path string) File {
	f := File{Version: 1, Harnesses: map[string]Entry{}}
	data, err := os.ReadFile(path)
	if err != nil {
		return f
	}
	var in File
	if json.Unmarshal(data, &in) != nil || in.Harnesses == nil {
		return f
	}
	in.Version = 1
	return in
}

// ReadEntry is the entry of the running build while it is a detection in force,
// otherwise the newer of it and the harness's shared one.
func ReadEntry(path, harness string, now time.Time) (Entry, bool) {
	f := Read(path)
	own, hasOwn := f.Harnesses[session.ClientKey(harness)]
	shared, hasShared := f.Harnesses[harness]
	if hasOwn && (detectionIsFresh(own, now) || !hasShared || !shared.FetchedAt.After(own.FetchedAt)) {
		return own, true
	}
	return shared, hasShared
}

// clientMaxAge drops the list of a build that stopped refreshing it.
const clientMaxAge = 7 * 24 * time.Hour

// Merge replaces the given harnesses and keeps the others, then writes the
// file atomically with owner-only permissions. A harness whose discovery
// failed must not be passed: its previous entry stays.
func Merge(path string, updates map[string]Entry) error {
	mergeMu.Lock()
	defer mergeMu.Unlock()
	unlock, err := lockCache(path)
	if err != nil {
		return err
	}
	defer unlock()
	return mergeLocked(path, updates)
}

// mergeMu serializes read-modify-write inside one process; lockCache does it
// across processes, and the atomic rename keeps the file valid for readers.
var mergeMu sync.Mutex

func mergeLocked(path string, updates map[string]Entry) error {
	f := Read(path)
	for h, e := range updates {
		// The shared entry serves callers that do not know their build.
		f.Harnesses[h] = e
		key := session.ClientKey(h)
		f.Harnesses[key] = e
		// `models discover` run by hand in a plain terminal does not know its
		// build: every build takes that list, then asks for its own again.
		// When CLAUDE_PID is set we are inside a session whose execpath is unset,
		// so keep per-build entries intact.
		if key == h && e.Source != session.SourceMCP && !(h == "claude-code" && os.Getenv("CLAUDE_PID") != "") {
			maps.DeleteFunc(f.Harnesses, func(k string, _ Entry) bool { return strings.HasPrefix(k, h+session.ClientSep) })
		}
	}
	maps.DeleteFunc(f.Harnesses, func(k string, e Entry) bool {
		return strings.Contains(k, session.ClientSep) && time.Since(e.FetchedAt) > clientMaxAge
	})
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".discovered.json-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}
