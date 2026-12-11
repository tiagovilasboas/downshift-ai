// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// orphanBackupAge is how old a copy under backups/ must be before the cleanup
// may remove it. Setup undo markers and backups younger than this stay.
const orphanBackupAge = 30 * 24 * time.Hour

// Names written by versions that no longer exist. Current code neither reads
// nor writes any of them (checked with grep over every Go source):
// mode.json (the "mode" key was removed 2026-11-02), adapt-memory.json (the
// adapt package is gone), scores-refresh.lock, session-models.json.bak-*
// (hand-made copies) and diagnostics/ (a one-off Codex hook-shape probe).
var (
	orphanStateFiles    = map[string]bool{"mode.json": true, "adapt-memory.json": true, "scores-refresh.lock": true}
	orphanStatePrefixes = []string{"session-models.json.bak-"}
	orphanStateDirs     = map[string]bool{"diagnostics": true}
)

// stampDirRe matches the stamp folders setup keeps under backups/.
var stampDirRe = lazyre.New(`^\d{8}T\d{6}\.\d+$`)

// cleanStateOrphans removes what old versions left in stateDir and returns the
// bytes it freed. It touches only the explicit names above and entries of
// backups/: old release binaries (downshift-v<digit>*, any age), and, once
// older than 30 days, claude-settings-*, mod-pre-*, report-clear-* and the
// files of a setup stamp folder that a newer stamp folder supersedes. The
// newest copy or "did not exist" marker of every path setup manages is kept,
// because setup undo reads exactly that one. Nothing outside stateDir is
// touched and symlinks are never followed. logs/ is written by an outside job
// and is left alone. Best effort: errors skip the entry.
func cleanStateOrphans(stateDir string, now time.Time) int64 {
	defer func() { _ = recover() }()
	if stateDir == "" || !filepath.IsAbs(stateDir) {
		return 0
	}
	var freed int64
	if entries, err := os.ReadDir(stateDir); err == nil {
		for _, e := range entries {
			if orphanStateName(e) {
				freed += removeOrphanTree(filepath.Join(stateDir, e.Name()))
			}
		}
	}
	return freed + cleanOrphanBackups(filepath.Join(stateDir, "backups"), now)
}

func orphanStateName(e fs.DirEntry) bool {
	n := e.Name()
	if e.IsDir() {
		return orphanStateDirs[n]
	}
	if orphanStateFiles[n] {
		return true
	}
	for _, p := range orphanStatePrefixes {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

func cleanOrphanBackups(root string, now time.Time) int64 {
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0
	}
	var freed int64
	var stamps []string
	for _, e := range entries {
		n, path := e.Name(), filepath.Join(root, e.Name())
		switch {
		case !e.IsDir() && isOldBinaryBackup(n):
			freed += removeOrphanTree(path)
		case stampDirRe.MatchString(n) && e.IsDir():
			stamps = append(stamps, n)
		case isAgedOrphanBackup(n) && orphanOlderThan(path, now):
			freed += removeOrphanTree(path)
		}
	}
	return freed + pruneSupersededStamps(root, stamps, now)
}

// isOldBinaryBackup matches downshift-v0.3.1, downshift-v0.4.3-29-g2b194330 ...
func isOldBinaryBackup(n string) bool {
	return len(n) > len("downshift-v") && strings.HasPrefix(n, "downshift-v") &&
		n[len("downshift-v")] >= '0' && n[len("downshift-v")] <= '9'
}

func isAgedOrphanBackup(n string) bool {
	return strings.HasPrefix(n, "mod-pre-") || strings.HasPrefix(n, "report-clear-") ||
		(strings.HasPrefix(n, "claude-settings-") && strings.HasSuffix(n, ".json"))
}

func orphanOlderThan(path string, now time.Time) bool {
	info, err := os.Lstat(path)
	return err == nil && now.Sub(info.ModTime()) > orphanBackupAge
}

// pruneSupersededStamps deletes, from stamp folders older than 30 days, the
// files for which a newer stamp folder holds a copy or marker of the same
// path. Names sort chronologically, so a plain string compare orders stamps.
func pruneSupersededStamps(root string, stamps []string, now time.Time) int64 {
	newest := map[string]string{}
	type item struct{ stamp, rel, abs string }
	var items []item
	for _, st := range stamps {
		base := filepath.Join(root, st)
		_ = filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, rerr := filepath.Rel(base, p)
			if rerr != nil {
				return nil
			}
			key := strings.TrimSuffix(rel, ".new")
			if st > newest[key] {
				newest[key] = st
			}
			items = append(items, item{st, key, p})
			return nil
		})
	}
	var freed int64
	for _, it := range items {
		if it.stamp >= newest[it.rel] || !orphanStampOlderThan(it.stamp, now) {
			continue
		}
		freed += removeOrphanTree(it.abs)
	}
	for _, st := range stamps {
		removeEmptyOrphanDirs(filepath.Join(root, st))
	}
	return freed
}

func orphanStampOlderThan(stamp string, now time.Time) bool {
	t, err := time.Parse("20060102T150405", strings.SplitN(stamp, ".", 2)[0])
	return err == nil && now.Sub(t) > orphanBackupAge
}

// removeEmptyOrphanDirs removes dir and its subfolders when they hold no files.
func removeEmptyOrphanDirs(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			removeEmptyOrphanDirs(filepath.Join(dir, e.Name()))
		}
	}
	_ = os.Remove(dir) // fails on a non-empty folder, which is the point
}

// removeOrphanTree deletes path (without following symlinks) and returns the bytes
// of the regular files it held.
func removeOrphanTree(path string) int64 {
	var size int64
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, ierr := d.Info(); ierr == nil {
				size += info.Size()
			}
		}
		return nil
	})
	if err := os.RemoveAll(path); err != nil {
		return 0
	}
	return size
}
