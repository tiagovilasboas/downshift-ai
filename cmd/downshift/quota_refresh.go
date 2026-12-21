// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

const quotaRefreshRetry = 4 * time.Minute

// Background quota refresh trigger (mirrors discover_refresh.go).
// Never waits for the CLI and never runs inside the hook process itself.
var (
	quotaRefreshSpawn = spawnQuotaRefresh
	quotaRefreshNow   = time.Now
)

// maybeRefreshQuota is fail-open: it never panics and never prints.
func maybeRefreshQuota(harness string) {
	defer func() { _ = recover() }()
	if cliQuotaCollectors[harness] == nil {
		return
	}
	now := quotaRefreshNow()
	if snap, _ := quota.Load(harness); snap != nil && now.Before(snap.ExpiresAt) {
		return
	}
	stamp, err := paths.Join("quota-" + harness + ".refresh")
	if err != nil {
		return
	}
	if fi, err := os.Stat(stamp); err == nil && now.Sub(fi.ModTime()) < quotaRefreshRetry {
		return
	}
	if err := touchQuotaStamp(stamp, now); err != nil {
		return
	}
	_ = quotaRefreshSpawn(harness)
}

func touchQuotaStamp(path string, now time.Time) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chtimes(path, now, now)
}

// spawnQuotaRefresh runs this binary detached, with stdio on the null device.
func spawnQuotaRefresh(harness string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "quota", "collect", "--harness="+harness)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	detachProcess(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
