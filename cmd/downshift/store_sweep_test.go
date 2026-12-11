// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor/learning"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/sensor"
)

const sweepDay = 24 * time.Hour

// seedAged writes data at root/rel (parents created) with mtime now-age.
func seedAged(t *testing.T, root, rel, data string, age time.Duration) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(-age)
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}
	return p
}

// ageSweepDir sets the mtime of a seeded folder, after its files were written.
func ageSweepDir(t *testing.T, root, rel string, age time.Duration) {
	t.Helper()
	at := time.Now().Add(-age)
	if err := os.Chtimes(filepath.Join(root, filepath.FromSlash(rel)), at, at); err != nil {
		t.Fatal(err)
	}
}

// seedSweepJSON seeds the JSON stores: sensor sessions, compaction history and
// learning entries, one expired and one fresh of each.
func seedSweepJSON(t *testing.T, state string) {
	t.Helper()
	now := time.Now().UTC()
	sessions := map[string]sensor.SessionObservation{
		"old": {SessionHash: "old", LastSeen: now.Add(-40 * sweepDay)},
		"new": {SessionHash: "new", LastSeen: now},
	}
	raw, _ := json.Marshal(sessions)
	seedAged(t, state, "context-sensor.json", string(raw), 0)
	var lines []string
	for _, at := range []time.Time{now.Add(-40 * sweepDay), now} {
		line, _ := json.Marshal(sensor.CompactionRecord{Timestamp: at.Format(time.RFC3339Nano), Harness: "claude-code", OutputBytes: 1})
		lines = append(lines, string(line))
	}
	seedAged(t, state, "context-compactions.jsonl", strings.Join(lines, "\n")+"\n", 0)
	for _, argv := range [][]string{{"npm", "audit"}, {"pip", "show"}} {
		if err := learning.Record(argv, []byte("x\n"), ""); err != nil {
			t.Fatal(err)
		}
	}
	p := filepath.Join(state, learning.StoreFileName)
	var store map[string]any
	data, _ := os.ReadFile(p)
	if err := json.Unmarshal(data, &store); err != nil {
		t.Fatal(err)
	}
	for _, e := range store["entries"].(map[string]any) {
		if words := e.(map[string]any)["signature"].(map[string]any)["words"].([]any); words[0] == "npm" {
			e.(map[string]any)["last_seen"] = now.Add(-100 * sweepDay).Format(time.RFC3339)
		}
	}
	data, _ = json.Marshal(store)
	seedAged(t, state, learning.StoreFileName, string(data), 0)
}

// TestSweepIdleStorageClearsEveryLocation seeds an expired and a fresh entry in
// every swept location and checks the sweep removes only the expired ones.
func TestSweepIdleStorageClearsEveryLocation(t *testing.T) {
	state, tmp := t.TempDir(), t.TempDir()
	t.Setenv(paths.EnvStateDir, state)
	for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(k, tmp)
	}
	hash := strings.Repeat("a", 64)
	gone := []string{
		seedAged(t, state, "ccr/old.txt", "x", 25*time.Hour),
		seedAged(t, state, "ccr-samples/old.txt", "x", 25*time.Hour),
		seedAged(t, state, "desktopview/old.view", "x", 20*time.Minute),
		seedAged(t, state, "read-dedup/old.json", "{}", 20*time.Minute),
		seedAged(t, state, "read-seen/old.json", "{}", 20*time.Minute),
		seedAged(t, state, "mcp-dedup/old.json", "{}", 2*time.Hour),
		seedAged(t, state, "read-cuts/old.json", "{}", 31*sweepDay),
		seedAged(t, state, "ccr-loop-old.json", "{}", 25*time.Hour),
		seedAged(t, state, "paused/"+hash, "", 13*time.Hour),
		seedAged(t, state, steeringSeenDir+"/old", "", 31*sweepDay),
		seedAged(t, state, mcpStampDirName+"/claude-code.old", "9", 15*sweepDay),
		seedAged(t, state, "backups/report-clear-20250101T000000Z/events.jsonl", "x", 0),
		seedAged(t, state, probeFileName, "{}", 15*sweepDay),
		seedAged(t, tmp, "downshift-spool-old", "x", 25*time.Hour),
		seedAged(t, tmp, "downshift-worker-old.txt", "x", 25*time.Hour),
		seedAged(t, tmp, "downshift-update-old/a", "x", 25*time.Hour),
	}
	ageSweepDir(t, tmp, "downshift-update-old", 25*time.Hour)
	fresh := []string{
		seedAged(t, state, "ccr/new.txt", "x", time.Minute),
		seedAged(t, state, "desktopview/new.view", "x", time.Minute),
		seedAged(t, state, "read-cuts/new.json", "{}", sweepDay),
		seedAged(t, state, "paused/"+strings.Repeat("b", 64), "", time.Hour),
		seedAged(t, state, "backups/report-clear-"+time.Now().UTC().Format("20060102T150405Z")+"/events.jsonl", "x", 0),
		seedAged(t, state, "backups/claude-settings-x", "x", 60*sweepDay),
		seedAged(t, tmp, "downshift-spool-new", "x", time.Hour),
		seedAged(t, tmp, "other-tool-old", "x", 60*sweepDay),
	}
	seedSweepJSON(t, state)

	sweepIdleStorage(time.Now())

	for _, p := range gone {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("expired %s kept", p)
		}
	}
	if _, err := os.Stat(filepath.Join(tmp, "downshift-update-old")); !os.IsNotExist(err) {
		t.Error("expired temp folder kept")
	}
	for _, p := range fresh {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("fresh %s removed: %v", p, err)
		}
	}
	checkSweptJSON(t, state)
}

// checkSweptJSON checks the JSON stores kept only their fresh entry.
func checkSweptJSON(t *testing.T, state string) {
	t.Helper()
	for file, absent := range map[string]string{
		"context-sensor.json":       `"old"`,
		"context-compactions.jsonl": time.Now().UTC().Add(-40 * sweepDay).Format("2006-01-02"),
		learning.StoreFileName:      `"npm"`,
	} {
		data, err := os.ReadFile(filepath.Join(state, file))
		if err != nil {
			t.Errorf("%s: %v", file, err)
			continue
		}
		if strings.Contains(string(data), absent) {
			t.Errorf("%s still holds the expired entry %s", file, absent)
		}
	}
}

func TestSweepStoresIfDueThrottles(t *testing.T) {
	state := t.TempDir()
	t.Setenv(paths.EnvStateDir, state)
	now := time.Now()
	first := seedAged(t, state, "ccr/a.txt", "x", 25*time.Hour)
	sweepStoresIfDue(now)
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Fatal("first sweep did not run")
	}
	second := seedAged(t, state, "ccr/b.txt", "x", 25*time.Hour)
	sweepStoresIfDue(now.Add(30 * time.Minute))
	if _, err := os.Stat(second); err != nil {
		t.Fatal("sweep ran again within the hour")
	}
	sweepStoresIfDue(now.Add(61 * time.Minute))
	if _, err := os.Stat(second); !os.IsNotExist(err) {
		t.Fatal("sweep did not run after the hour")
	}
}

func TestSweepStoresIfDueCreatesNoStateDir(t *testing.T) {
	state := filepath.Join(t.TempDir(), "absent")
	t.Setenv(paths.EnvStateDir, state)
	sweepStoresIfDue(time.Now())
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatalf("sweep created the state dir: %v", err)
	}
}
