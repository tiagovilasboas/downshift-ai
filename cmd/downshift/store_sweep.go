// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// storeSweepFile stamps the last sweep of idle storage; its mtime is all that
// is read.
const storeSweepFile = "ccr-sweep.stamp"

// storeSweepEvery bounds the sweep to one per hour across every session and
// harness, so a hook pays one stat on all other events.
const storeSweepEvery = time.Hour

// sweepStoresIfDue runs the idle-storage sweep (idleSweeps) when the last one
// is older than storeSweepEvery. Most stores prune only when they write, so
// without this an idle store keeps expired data on disk. The shared hook
// runner and the SessionStart hook call it for every harness. It fails open
// and never blocks the hook.
func sweepStoresIfDue(now time.Time) {
	defer func() { _ = recover() }()
	stamp, err := paths.Join(storeSweepFile)
	if err != nil {
		return
	}
	if info, err := os.Stat(stamp); err == nil && now.Sub(info.ModTime()) < storeSweepEvery {
		return
	}
	if !stateDirExists() {
		return // nothing was ever written: create nothing
	}
	if f, err := os.OpenFile(stamp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600); err == nil {
		_ = f.Close()
	}
	_ = os.Chtimes(stamp, now, now)
	sweepIdleStorage(now)
}

// stateDirExists reports whether the state directory is there; the sweep never
// creates it.
func stateDirExists() bool {
	dir, err := paths.StateDir()
	if err != nil {
		return false
	}
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}

// sweepIdleStorage runs every purge policy once. Each runs on its own, so one
// that panics or fails leaves the others to run.
func sweepIdleStorage(now time.Time) {
	for _, sweep := range idleSweeps {
		func() {
			defer func() { _ = recover() }()
			sweep(now)
		}()
	}
}
