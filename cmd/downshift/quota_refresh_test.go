// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

// No test may start a real `downshift quota collect` process.
func init() {
	quotaRefreshSpawn = func(string) error { return nil }
}

func countQuotaSpawns(t *testing.T) *atomic.Int32 {
	t.Helper()
	var n atomic.Int32
	old := quotaRefreshSpawn
	quotaRefreshSpawn = func(string) error { n.Add(1); return nil }
	t.Cleanup(func() { quotaRefreshSpawn = old })
	return &n
}

func TestMaybeRefreshQuota_MissingRateLimitedAndFresh(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", dir)
	oldNow := quotaRefreshNow
	t.Cleanup(func() { quotaRefreshNow = oldNow })
	now := time.Now().UTC()
	quotaRefreshNow = func() time.Time { return now }

	n := countQuotaSpawns(t)

	// No collector registered: never spawns.
	maybeRefreshQuota("kirocrew")
	if got := n.Load(); got != 0 {
		t.Fatalf("unsupported harness spawned %d times, want 0", got)
	}

	// Missing snapshot: spawns once; second call within retry window is throttled.
	maybeRefreshQuota("antigravity")
	maybeRefreshQuota("antigravity")
	if got := n.Load(); got != 1 {
		t.Fatalf("two hooks started %d refreshes, want 1", got)
	}

	// After retry window with no snapshot, spawns again.
	now = now.Add(quotaRefreshRetry + time.Second)
	maybeRefreshQuota("antigravity")
	if got := n.Load(); got != 2 {
		t.Fatalf("after retry window spawned %d times, want 2", got)
	}

	// Fresh snapshot skips refresh even past retry window.
	used := 20.0
	snap := quota.Snapshot{
		Version:    1,
		Harness:    "antigravity",
		Source:     "antigravity-usage",
		ObservedAt: now,
		ExpiresAt:  now.Add(5 * time.Minute),
		Windows:    []quota.Window{{ID: "gemini-5h", Scope: "harness", UsedPercent: &used, ResetsAt: now.Add(time.Hour)}},
	}
	if err := quota.Store(filepath.Join(dir, "quota.json"), snap); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	maybeRefreshQuota("antigravity")
	if got := n.Load(); got != 2 {
		t.Fatalf("fresh snapshot spawned %d times, want 2", got)
	}
}
