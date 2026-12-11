// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

// doctorDiskWarnBytes is the state-dir size above which doctor warns.
const doctorDiskWarnBytes int64 = 500 << 20

const doctorDiskFix = "see docs/guides/config.md Storage and purge"

// stateDirUsage totals the regular files under dir. Unreadable entries are
// skipped; the figure is informational.
func stateDirUsage(dir string) (bytes int64, files int) {
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if info, ierr := d.Info(); ierr == nil {
			bytes += info.Size()
			files++
		}
		return nil
	})
	return bytes, files
}

// checkDiskUse reports Downshift's disk use in the state directory: size and
// file count only, no file names. A warning only above doctorDiskWarnBytes.
func checkDiskUse(rep *doctorReport, dir string) {
	n, files := stateDirUsage(dir)
	c := doctorCheck{ID: "disk use", Status: doctorOK, Detail: fmt.Sprintf("state dir: %s in %d files", humanBytes(n), files)}
	if n > doctorDiskWarnBytes {
		c.Status, c.Fix = doctorWarn, doctorDiskFix
	}
	rep.add(c)
}
