// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/mainwork"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// sweepRotatedLogs deletes rotated log generations older than RotatedMaxAge.
// Rotation prunes them only when the live log rotates, which an idle log
// never does. Each path comes from the package that writes the log; the live
// logs are never touched.
func sweepRotatedLogs(now time.Time) {
	for _, path := range []func() (string, error){paths.EventsPath, paths.AgentsPath, mainwork.Path} {
		if p, err := path(); err == nil {
			_ = telemetry.PruneAgedBackups(p, now, telemetry.RotatedMaxAge)
		}
	}
	retrievals := func() (string, error) { return paths.Join(execwrap.RetrievalsFileName) }
	for _, path := range []func() (string, error){execwrap.EventsPath, execwrap.SkipsPath, retrievals} {
		if p, err := path(); err == nil {
			_ = execwrap.PruneAgedGenerations(p, now, execwrap.RotatedMaxAge)
		}
	}
}

// sweepStateOrphans removes what old versions left in the state dir
// (state_orphans.go).
func sweepStateOrphans(now time.Time) {
	if dir, err := paths.StateDir(); err == nil {
		_ = cleanStateOrphans(dir, now)
	}
}
