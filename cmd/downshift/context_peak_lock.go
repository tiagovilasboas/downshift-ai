// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// contextPeakLockStale is how old a lock file may be before it is taken as
// left behind by a hook that died; a live holder keeps it for milliseconds.
const contextPeakLockStale = 5 * time.Second

// lockContextPeakState takes an exclusive lock beside the state file so
// parallel spawns of one message read and write the band one at a time. It
// gives up after about 200 ms; the caller then emits no note, never a repeat. A
// directory it cannot write to ends the wait at once, after a few ms on a
// permission error: Windows gives one for a lock still being deleted.
func lockContextPeakState(state string) (unlock func(), ok bool) {
	lock := state + ".lock"
	for i, refused := 0, 0; i < 20; i++ {
		f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			f.Close()
			return func() { _ = os.Remove(lock) }, true
		}
		if !errors.Is(err, fs.ErrExist) {
			if refused++; refused > 3 || !errors.Is(err, fs.ErrPermission) {
				return nil, false
			}
			time.Sleep(time.Millisecond)
			continue
		}
		if paths.ReclaimStaleLock(lock, contextPeakLockStale) {
			continue
		}
		time.Sleep(10 * time.Millisecond)
	}
	return nil, false
}
