// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// dedupStores pairs each dedup directory with the TTL its writer prunes by.
var dedupStores = []struct {
	subdir string
	ttl    time.Duration
}{
	{readDedupSubdir, readDedupTTL},
	{readSeenSubdir, readDedupTTL},
	{mcpDedupSubdir, mcpDedupTTL},
	{readCutSubdir, readCutTTL},
	{contextRebuiltSubdir, 2 * readDedupTTL}, // outlives every record it hides
}

// SweepDedup runs the write-time prune of every dedup directory with nothing
// to keep, so records of an idle store expire too. Best effort.
func SweepDedup(now time.Time) {
	for _, s := range dedupStores {
		if dir, err := paths.Join(s.subdir); err == nil {
			pruneDedupDir(dir, "", s.ttl, now)
		}
	}
}
