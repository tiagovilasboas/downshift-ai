// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package selfupdate

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// siblingPrefix names the new binary writeSibling stages next to the target.
const siblingPrefix = ".downshift-update-"

// staleSiblingAge is when a staged binary is the leftover of an interrupted
// update rather than one in flight.
const staleSiblingAge = time.Hour

// removeStaleSiblings deletes staged binaries an interrupted update left next
// to target. It runs at the start of the next update, never from a hook: the
// binary's directory may be read-only. Only regular files are removed; errors
// are ignored.
func removeStaleSiblings(target string, now time.Time) {
	dir := filepath.Dir(target)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasPrefix(e.Name(), siblingPrefix) {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > staleSiblingAge {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
