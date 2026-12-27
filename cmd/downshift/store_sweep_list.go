// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/ccr"
	"github.com/tiagovilasboas/downshift-ai/internal/compressor/learning"
	"github.com/tiagovilasboas/downshift-ai/internal/desktopview"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/sensor"
	"github.com/tiagovilasboas/downshift-ai/internal/sessionnote"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// idleSweeps is every purge policy that must run while its writer is idle
// (docs/guides/config.md, "Storage and purge"). Each owner keeps its own
// policy; this list only calls them. Write-time pruning stays where it is.
var idleSweeps = []func(time.Time){
	func(now time.Time) {
		if s, err := sessionnote.Default(); err == nil {
			s.Sweep(now)
		}
	},
	func(time.Time) {
		if s, err := ccr.Default(); err == nil {
			s.Sweep()
		}
	},
	func(time.Time) {
		if s, err := ccr.DefaultSampler(); err == nil {
			s.Sweep()
		}
	},
	func(now time.Time) {
		if s, err := sensor.DefaultStore(); err == nil {
			_ = s.Sweep(now)
		}
	},
	func(now time.Time) { _ = learning.Sweep(now) },
	func(time.Time) {
		if s, err := desktopview.Default(); err == nil {
			s.Sweep()
		}
	},
	telemetry.SweepPauseMarkers,
	postrun.SweepDedup,
	execwrap.SweepAntiLoop,
	func(now time.Time) {
		if dir, err := paths.Join(steeringSeenDir); err == nil {
			pruneSteeringMarkers(dir, "", now)
		}
	},
	func(now time.Time) {
		if dir, err := paths.Join(mcpStampDirName); err == nil {
			pruneMCPStamps(dir, now)
		}
	},
	sweepReportClearBackups,
	func(now time.Time) {
		if p, err := paths.Join(probeFileName); err == nil {
			removeOlderThan(p, probeMaxAge, now)
		}
	},
	func(now time.Time) { sweepTempLeaks(os.TempDir(), now) },
	sweepRotatedLogs,
	sweepStateOrphans,
}
