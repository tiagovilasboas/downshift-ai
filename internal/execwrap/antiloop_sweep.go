// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// SweepAntiLoop deletes stale ccr-loop-*.json files when no run is failing,
// the case the write-time sweep never reaches. Best effort.
func SweepAntiLoop(now time.Time) {
	if dir, err := paths.StateDir(); err == nil {
		sweepStaleAntiLoop(dir, "", now)
	}
}
