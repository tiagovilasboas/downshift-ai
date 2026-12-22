// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package paths

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

var staleLockSeq atomic.Uint64

// ReclaimStaleLock removes a lock file or directory left behind by a holder
// that died, and reports whether the caller may try to take the lock at once.
// A lock is stale when its mtime is more than maxAge away from now: a time that
// far in the future (a clock set back) would otherwise never age. One caller at
// a time decides, behind lock+".reclaim", and the lock is renamed to a unique
// sibling before removal, so nobody deletes a fresh lock taken in between.
func ReclaimStaleLock(lock string, maxAge time.Duration) bool {
	reclaim := lock + ".reclaim"
	if err := os.Mkdir(reclaim, 0o700); err != nil {
		if info, statErr := os.Lstat(reclaim); statErr == nil && staleLock(info, maxAge) {
			removeRenamed(reclaim)
		}
		return false
	}
	defer os.Remove(reclaim)

	info, err := os.Lstat(lock)
	if err != nil {
		return os.IsNotExist(err)
	}
	return staleLock(info, maxAge) && removeRenamed(lock)
}

func staleLock(info os.FileInfo, maxAge time.Duration) bool {
	return time.Since(info.ModTime()).Abs() > maxAge
}

func removeRenamed(path string) bool {
	stale := fmt.Sprintf("%s.stale.%d.%d", path, os.Getpid(), staleLockSeq.Add(1))
	if os.Rename(path, stale) != nil {
		return false
	}
	_ = os.Remove(stale)
	return true
}
