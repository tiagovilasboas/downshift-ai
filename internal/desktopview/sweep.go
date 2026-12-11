// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package desktopview

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SweepMaxBytes caps the whole store: past it, the oldest views go first.
const SweepMaxBytes = 20 << 20

// sweepTempAge is when a ".put-*.tmp" an interrupted Save left is stale.
const sweepTempAge = time.Hour

// Sweep deletes every view past TTL, not only the one Load happens to read,
// removes stale temp files, and trims the store to SweepMaxBytes oldest first.
// Only regular files are touched. Best effort: errors are ignored.
func (s Store) Sweep() {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return
	}
	now := s.now()
	type view struct {
		path  string
		size  int64
		mtime time.Time
	}
	var live []view
	var total int64
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		p, age := filepath.Join(s.Dir, e.Name()), now.Sub(info.ModTime())
		switch {
		case strings.HasPrefix(e.Name(), ".put-") && age > sweepTempAge:
			_ = os.Remove(p)
		case strings.HasSuffix(e.Name(), ".view") && s.TTL > 0 && age > s.TTL:
			_ = os.Remove(p)
		case strings.HasSuffix(e.Name(), ".view"):
			live = append(live, view{p, info.Size(), info.ModTime()})
			total += info.Size()
		}
	}
	sort.Slice(live, func(i, j int) bool { return live[i].mtime.Before(live[j].mtime) })
	for _, v := range live {
		if total <= SweepMaxBytes {
			return
		}
		if os.Remove(v.path) == nil {
			total -= v.size
		}
	}
}
