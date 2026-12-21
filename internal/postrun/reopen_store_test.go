// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// A store read is netted after the run only on a harness whose store reads
// StoreReadsAfterRun assigns to the post-run hook; elsewhere the pre-run hook
// netted it, so the post-run hook leaves it alone.
func TestNoteReopenFor_StoreReadFollowsSharedRule(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	call := shellOut("cat ~/.downshift/ccr/0123456789ab.txt", "line\n")
	cases := []struct {
		name string
		caps core.HarnessCapabilities
		want int
	}{
		{"post-run payload read but not replaced: pre-run nets it", core.HarnessCapabilities{}, 0},
		{"post-run replaces output: nets the exact bytes", core.HarnessCapabilities{ReplacesToolOutput: []core.ToolCategory{core.CategoryShell}}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(paths.EnvStateDir, dir)
			NoteReopenFor(tc.caps, call, call, Options{Session: "hashed-s1"}, now)
			if got := reopenRetrievals(t, dir); len(got) != tc.want {
				t.Fatalf("retrievals = %v, want %d", got, tc.want)
			}
		})
	}
}

// Lock files telemetry.LockFile leaves next to a record are pruned once the
// record is gone and the lock file is older than the TTL; a fresh one, one
// whose record lives, and the kept record's own are left in place.
func TestPruneDedupDir_LockFiles(t *testing.T) {
	dir := t.TempDir()
	now := time.Unix(1_800_000_000, 0)
	ttl := time.Hour
	old, fresh := now.Add(-2*ttl), now.Add(-time.Minute)
	files := map[string]time.Time{
		"orphan.json.lock":  old,   // no record, stale: pruned
		"recent.json.lock":  fresh, // no record, may be held: kept
		"live.json":         fresh,
		"live.json.lock":    old, // record lives: kept
		"expired.json":      old,
		"expired.json.lock": old, // record pruned now, stale: pruned
		"keep.json.lock":    old, // the caller's own lock: kept
	}
	for name, at := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	pruneDedupDir(dir, filepath.Join(dir, "keep.json"), ttl, now)
	want := map[string]bool{
		"orphan.json.lock": false, "recent.json.lock": true, "live.json": true,
		"live.json.lock": true, "expired.json": false, "expired.json.lock": false,
		"keep.json.lock": true,
	}
	for name, exists := range want {
		_, err := os.Stat(filepath.Join(dir, name))
		if got := err == nil; got != exists {
			t.Errorf("%s exists = %v, want %v", name, got, exists)
		}
	}
}

// updateReopen marks its lock file as used, so the prune never treats a lock
// in use as orphaned.
func TestUpdateReopen_TouchesLockFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(paths.EnvStateDir, dir)
	now := time.Now().Truncate(time.Second)
	updateReopen("s", "", now, func(r *reopenRecord) bool { r.Edit = 1; return true })
	p, err := reopenPath("s", "")
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p + ".lock")
	if os.IsNotExist(err) {
		t.Skip("lock fallback removes its file on unlock")
	}
	if err != nil || !info.ModTime().Equal(now) {
		t.Fatalf("lock file mtime = %v (err %v), want %v", info, err, now)
	}
}
