// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/sessionnote"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// runUninstall is `downshift uninstall [--yes] [--dry-run] [--purge]`:
// Restores all harness hook configurations from their latest backups (.bak)
// and cleans up generated wrapper scripts and session notes. With --purge, also cleans state caches.
func runUninstall(args []string, in io.Reader, out, errw io.Writer) int {
	purge := false
	var names []string // the harnesses asked for; none means every one
	// --all: setup may have run once per harness, and an uninstall takes back
	// every run, not the last one.
	setupArgs := []string{"--undo", "--all"}

	for _, a := range args {
		switch a {
		case "--purge":
			purge = true
		case "-h", "--help":
			fmt.Fprint(out, uninstallUsage)
			return 0
		default:
			setupArgs = append(setupArgs, a)
			if !strings.HasPrefix(a, "-") {
				names = append(names, a)
			}
		}
	}

	fmt.Fprintln(out, "Downshift: uninstalling hooks and restoring harness configs...")
	rc := runSetup(setupArgs, in, out, errw)
	if rc != 0 {
		return rc
	}

	dryRun := false
	for _, a := range args {
		if a == "--dry-run" {
			dryRun = true
			break
		}
	}

	if dryRun {
		fmt.Fprintln(out, "\nDry run: no changes written.")
		return 0
	}
	// Restoring a backup removes the hooks only when they were not in it, so
	// look at the files before saying they are gone or removing what they use.
	home, _ := os.UserHomeDir()
	left := hooksLeft(home, names)
	if stateDir, err := paths.StateDir(); err == nil {
		switch {
		case purge:
			_ = os.RemoveAll(stateDir)
			purgeBackups(home)
			fmt.Fprintln(out, "Downshift: all state files, caches, and backups purged.")
		case len(hooksAnywhere(home)) == 0:
			_ = os.RemoveAll(filepath.Join(stateDir, "bin"))
			if len(names) == 0 {
				removeSessionNotes(out, errw)
			}
		}
	}
	if len(left) > 0 {
		fmt.Fprintln(errw, "\nDownshift: these files still run Downshift hooks; remove the entries by hand:")
		for _, f := range left {
			fmt.Fprintf(errw, "  %s\n", f)
		}
		return 1
	}
	fmt.Fprintln(out, "\n✓ Downshift uninstalled. No Downshift hook is left in the harness configs it covered.")
	return 0
}

// removeSessionNotes deletes the session notes: with the hooks gone, nothing
// would expire them. An uninstall of one harness keeps them, since the others
// still read and expire them.
func removeSessionNotes(out, errw io.Writer) {
	store, err := sessionnote.Default()
	if err != nil {
		return
	}
	if _, err := os.Lstat(store.Dir); err != nil {
		return
	}
	if err := os.RemoveAll(store.Dir); err != nil {
		fmt.Fprintf(errw, "Downshift: session notes not removed: %v\n", err)
		return
	}
	fmt.Fprintln(out, "Downshift: session notes removed.")
}

func purgeBackups(home string) {
	if home == "" {
		return
	}
	harnessDirs := []string{
		filepath.Join(home, ".claude"),
		filepath.Join(home, ".codex"),
		filepath.Join(home, ".cursor"),
		filepath.Join(home, ".kiro"),
		filepath.Join(home, ".gemini", "config"),
		filepath.Join(home, ".config", "opencode"),
	}
	for _, dir := range harnessDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && strings.Contains(e.Name(), setup.BackupInfix) {
				_ = os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
}

const uninstallUsage = `usage: downshift uninstall [--dry-run] [--yes] [--purge]

Restore every harness hook configuration from its latest backup, and remove wrappers and session notes.
  --dry-run   Show what would be restored, write nothing
  --yes, -y   Do not prompt before restoring
  --purge     Also remove ~/.downshift state dir and purge all backup files
`
