// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package telemetry

import (
	"os"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// SweepPauseMarkers deletes pause markers past PauseTTL. SessionPaused already
// ignores them; this takes them off the disk. Only regular files named like a
// session hash are touched. Best effort: errors are ignored.
func SweepPauseMarkers(now time.Time) {
	dir, err := paths.Join("paused")
	if err != nil {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.Type().IsRegular() || !ValidSessionHash(e.Name()) {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) >= PauseTTL {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
