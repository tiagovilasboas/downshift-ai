// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

const (
	// reportClearBackupPrefix names the folder `report clear` moves files to.
	reportClearBackupPrefix = "report-clear-"
	// reportClearBackupMaxAge is how long a `report clear` backup is kept.
	reportClearBackupMaxAge = 30 * 24 * time.Hour
	// probeFileName is the `downshift probe` log; probeMaxAge deletes it once
	// nothing has been recorded for that long.
	probeFileName = "probe.jsonl"
	probeMaxAge   = 14 * 24 * time.Hour
	// tempLeakMaxAge is when a Downshift file in the OS temp directory is the
	// leftover of a crashed run rather than one in flight.
	tempLeakMaxAge = 24 * time.Hour
)

// tempLeakPrefixes are the names Downshift gives its files and folders in the
// OS temp directory. A normal run deletes its own; a crash leaves them.
var tempLeakPrefixes = []string{
	execwrap.SpoolTempPrefix,
	workers.ReportTempPrefix,
	"downshift-update-", // update_install.go
	"downshift-smoke-",  // setup_smoke.go
}

// sweepReportClearBackups deletes `report clear` backups older than
// reportClearBackupMaxAge, aged by the time in their name (by mtime when the
// name has none). Symlinks and other names are left alone.
func sweepReportClearBackups(now time.Time) {
	dir, err := paths.Join("backups")
	if err != nil {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		stamp, ok := strings.CutPrefix(e.Name(), reportClearBackupPrefix)
		if !ok || !e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		at, err := time.Parse("20060102T150405Z", stamp)
		if err != nil {
			info, ierr := e.Info()
			if ierr != nil {
				continue
			}
			at = info.ModTime()
		}
		if now.Sub(at) > reportClearBackupMaxAge {
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}

// removeOlderThan deletes the regular file p when it was last written more
// than maxAge ago.
func removeOlderThan(p string, maxAge time.Duration, now time.Time) {
	if info, err := paths.RegularFile(p); err == nil && now.Sub(info.ModTime()) > maxAge {
		_ = os.Remove(p)
	}
}

// sweepTempLeaks deletes, in tmp, files and folders named with one of
// tempLeakPrefixes that the current user owns and that are older than
// tempLeakMaxAge. Symlinks and anything else are never touched.
func sweepTempLeaks(tmp string, now time.Time) {
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !hasTempLeakPrefix(e.Name()) || !(e.Type().IsRegular() || e.IsDir()) {
			continue
		}
		info, err := e.Info()
		if err != nil || !paths.OwnedByCaller(info) || now.Sub(info.ModTime()) <= tempLeakMaxAge {
			continue
		}
		_ = os.RemoveAll(filepath.Join(tmp, e.Name()))
	}
}

func hasTempLeakPrefix(name string) bool {
	for _, p := range tempLeakPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}
