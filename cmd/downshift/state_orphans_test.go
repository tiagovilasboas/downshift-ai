// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanStateOrphans(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	state := t.TempDir()
	outside := t.TempDir()
	keepOutside := filepath.Join(outside, "keep.txt")
	write := func(rel, body string, age time.Duration) {
		t.Helper()
		p := filepath.Join(state, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		mt := now.Add(-age)
		if err := os.Chtimes(p, mt, mt); err != nil {
			t.Fatal(err)
		}
	}
	// Dirs age through the mtime of their own entry, set after the files.
	ageDir := func(rel string, age time.Duration) {
		mt := now.Add(-age)
		if err := os.Chtimes(filepath.Join(state, filepath.FromSlash(rel)), mt, mt); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(keepOutside, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Orphans.
	write("mode.json", "{}", day)
	write("adapt-memory.json", "{}", day)
	write("scores-refresh.lock", "1", day)
	write("session-models.json.bak-20261028", "{}", day)
	write("diagnostics/codex-hook-shape.jsonl", "abcd", day)
	write("backups/downshift-v0.3.1", "binary", day)
	write("backups/downshift-v0.4.3-29-g2b194330", "binary", day)
	write("backups/claude-settings-20261102T140430Z.json", "{}", 40*day)
	write("backups/mod-pre-337-20261203/README.md", "x", 40*day)
	ageDir("backups/mod-pre-337-20261203", 40*day)
	write("backups/report-clear-20261101T031734Z/events.jsonl", "x", 40*day)
	ageDir("backups/report-clear-20261101T031734Z", 40*day)
	// Old stamp folder: .a is superseded, .m (marker) is the newest for its path.
	write("backups/20261101T000000.000001/.claude/settings.json", "old", 40*day)
	write("backups/20261101T000000.000001/.codex/hooks.json.new", "", 40*day)
	write("backups/20261105T000000.000001/.claude/settings.json", "newer", 36*day)

	// Must survive.
	write("backups/mod-pre-fresh/README.md", "x", 2*day)
	ageDir("backups/mod-pre-fresh", 2*day)
	write("backups/report-clear-20261210T031734Z/events.jsonl", "x", day)
	ageDir("backups/report-clear-20261210T031734Z", day)
	write("backups/downshift-notabinary", "x", 100*day)
	write("backups/20261208T000000.000001/.claude/settings.json", "recent", 3*day)
	write("backups/20261208T000000.000001/.kiro/x.new", "", 3*day)
	write("events.jsonl", "keep", 100*day)
	write("config.yaml", "keep", 100*day)
	write("logs/launchd.log", "keep", 100*day)
	write("policy.json.downshift-bak-20261116T145228.383926", "keep", 100*day)
	write("session-models.json", "keep", 100*day)
	write("ccr/mode.json", "keep", 100*day) // nested name is not top-level state
	link := filepath.Join(state, "diagnostics-link")
	if err := os.Symlink(outside, link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}

	freed := cleanStateOrphans(state, now)
	if freed < 12+2*int64(len("binary")) {
		t.Errorf("freed = %d, want the orphan bytes counted", freed)
	}

	gone := []string{
		"mode.json", "adapt-memory.json", "scores-refresh.lock", "session-models.json.bak-20261028",
		"diagnostics", "backups/downshift-v0.3.1", "backups/downshift-v0.4.3-29-g2b194330",
		"backups/claude-settings-20261102T140430Z.json", "backups/mod-pre-337-20261203",
		"backups/report-clear-20261101T031734Z",
		"backups/20261101T000000.000001/.claude/settings.json", "backups/20261105T000000.000001", // superseded by 1208
	}
	kept := []string{
		"backups/mod-pre-fresh/README.md", "backups/report-clear-20261210T031734Z/events.jsonl",
		"backups/downshift-notabinary", "backups/20261208T000000.000001/.claude/settings.json",
		"backups/20261208T000000.000001/.kiro/x.new",
		"backups/20261101T000000.000001/.codex/hooks.json.new", // newest for its path: undo needs it
		"events.jsonl", "config.yaml", "logs/launchd.log", "session-models.json",
		"policy.json.downshift-bak-20261116T145228.383926", "ccr/mode.json", "diagnostics-link",
	}
	for _, rel := range gone {
		if _, err := os.Lstat(filepath.Join(state, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s should be gone (err=%v)", rel, err)
		}
	}
	for _, rel := range kept {
		if _, err := os.Lstat(filepath.Join(state, filepath.FromSlash(rel))); err != nil {
			t.Errorf("%s should stay: %v", rel, err)
		}
	}
	if _, err := os.Stat(keepOutside); err != nil {
		t.Errorf("file outside the state dir was touched: %v", err)
	}
}

func TestCleanStateOrphansRejectsBadRoot(t *testing.T) {
	if got := cleanStateOrphans("", time.Now()); got != 0 {
		t.Errorf("empty root freed %d", got)
	}
	if got := cleanStateOrphans("relative/dir", time.Now()); got != 0 {
		t.Errorf("relative root freed %d", got)
	}
}
