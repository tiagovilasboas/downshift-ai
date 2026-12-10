// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// The report's context-log facts (tool definitions, tool calls, sizes) are
// kept per session log, so a report reads only the logs that are new or
// changed since the last one and its Next steps do not depend on how much of
// a large log store fits in the time budget. One entry per log: a hash of its
// path, its mtime and size, and what the reader said (names and counts; the
// working directory is dropped). No path, prompt, argument or text is stored.
const (
	fixedContextCacheFile    = "fixed-context-cache.json"
	fixedContextCacheVersion = 1
	// fixedContextCacheMaxAge drops the entry of a log last modified longer
	// ago; the widest window the facts serve is the report's own.
	fixedContextCacheMaxAge = 90 * 24 * time.Hour
	// fixedContextCacheMaxEntries bounds one harness's entries, newest kept.
	fixedContextCacheMaxEntries = 2000
)

// cachedLog is what one read of one session log gave.
type cachedLog struct {
	Mod     int64                `json:"mod"`  // mtime, Unix nanoseconds
	Size    int64                `json:"size"` // bytes
	OK      bool                 `json:"ok"`   // the reader kept the session
	Session fixedcontext.Session `json:"session"`
	ReadAt  int64                `json:"read_at"` // Unix seconds
}

type fixedContextCache struct {
	Version   int                             `json:"version"`
	Harnesses map[string]map[string]cachedLog `json:"harnesses"`
	dirty     bool
}

func fixedContextCachePath() (string, error) {
	dir, err := paths.StateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, fixedContextCacheFile), nil
}

// loadFixedContextCache reads the cache; a missing, unreadable or other-version
// file is an empty cache (every log is read again).
func loadFixedContextCache() *fixedContextCache {
	c := &fixedContextCache{Version: fixedContextCacheVersion, Harnesses: map[string]map[string]cachedLog{}}
	path, err := fixedContextCachePath()
	if err != nil {
		return c
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return c
	}
	var f fixedContextCache
	if json.Unmarshal(raw, &f) != nil || f.Version != fixedContextCacheVersion || f.Harnesses == nil {
		return c
	}
	return &f
}

// logKey is the entry key of a log: a hash of its path, never the path.
func logKey(path string) string {
	sum := sha256.Sum256([]byte(filepath.ToSlash(path)))
	return hex.EncodeToString(sum[:8])
}

// lookup returns the cached read of f when its mtime and size are unchanged.
func (c *fixedContextCache) lookup(harness string, f fixedcontext.File) (cachedLog, bool) {
	e, ok := c.Harnesses[harness][logKey(f.Path)]
	return e, ok && e.Mod == f.Mod.UnixNano() && e.Size == f.Size
}

// store records one fresh read (the working directory dropped).
func (c *fixedContextCache) store(harness string, f fixedcontext.File, s fixedcontext.Session, ok bool, now time.Time) {
	s.Dir = ""
	if c.Harnesses[harness] == nil {
		c.Harnesses[harness] = map[string]cachedLog{}
	}
	c.Harnesses[harness][logKey(f.Path)] = cachedLog{Mod: f.Mod.UnixNano(), Size: f.Size, OK: ok, Session: s, ReadAt: now.Unix()}
	c.dirty = true
}

// save prunes old entries and writes the cache atomically, only when a read
// added something. Best effort: a failed write only means a slower next report.
func (c *fixedContextCache) save(now time.Time) {
	if !c.dirty {
		return
	}
	for h, entries := range c.Harnesses {
		keys := make([]string, 0, len(entries))
		for k, e := range entries {
			if now.Sub(time.Unix(0, e.Mod)) > fixedContextCacheMaxAge {
				delete(entries, k)
				continue
			}
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return entries[keys[i]].Mod > entries[keys[j]].Mod })
		for _, k := range keys[min(len(keys), fixedContextCacheMaxEntries):] {
			delete(entries, k)
		}
		c.Harnesses[h] = entries
	}
	path, err := fixedContextCachePath()
	if err != nil {
		return
	}
	raw, err := json.Marshal(c)
	if err != nil || os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), fixedContextCacheFile+".*.tmp")
	if err != nil {
		return
	}
	_, werr := tmp.Write(raw)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
		_ = os.Remove(tmp.Name())
	}
}

// lookupOrNil and storeOrNil let a nil cache (tests, no state dir) read every log.
func (c *fixedContextCache) lookupOrNil(harness string, f fixedcontext.File) (cachedLog, bool) {
	if c == nil {
		return cachedLog{}, false
	}
	return c.lookup(harness, f)
}

func (c *fixedContextCache) storeOrNil(harness string, f fixedcontext.File, s fixedcontext.Session, ok bool, now time.Time) {
	if c != nil {
		c.store(harness, f, s, ok, now)
	}
}
