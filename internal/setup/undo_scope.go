// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A plain --undo takes back one run: the files whose newest backup carries the
// newest stamp. --all restores the newest backup of every file instead, however
// old it is (the uninstall path).

const stampLayout = "20060102T150405.000000"

// runStamp is the one stamp all writes of a setup run share.
func (o Options) runStamp() string {
	if o.stamp != "" {
		return o.stamp
	}
	now := time.Now
	if o.Now != nil {
		now = o.Now
	}
	return now().UTC().Format(stampLayout)
}

// stampOf reads the run stamp of a backup or marker of path, in both layouts.
func (o Options) stampOf(path, backup string) string {
	if name, ok := strings.CutPrefix(backup, path+BackupInfix); ok {
		return strings.TrimSuffix(name, ".new")
	}
	s := o.store()
	for _, c := range s.stored(path) {
		if c.file == backup {
			return c.stamp
		}
	}
	return ""
}

// hasRunCopy reports whether this run already kept a copy of the file: a second
// write must not replace the pre-run state with the half-done one.
func hasRunCopy(p Plan, stamp string) bool {
	copies := []string{p.Path + BackupInfix + stamp}
	if dest, ok := storeOf(p.Bases).location(p.Path, stamp, false); ok {
		copies = append(copies, dest)
	}
	for _, c := range copies {
		for _, name := range []string{c, c + ".new"} {
			if _, err := os.Lstat(name); err == nil {
				return true
			}
		}
	}
	return false
}

// cliStampFile records which run registered the server through a harness CLI,
// which leaves no backup of ours behind. "" when the state dir is unknown.
func (o Options) cliStampFile(t Target) string {
	if s := o.store(); s.state != "" {
		name := "mcp-cli-" + t.Name
		if t.moved { // one stamp per config directory, or a second account's run would hide the first's
			name += fmt.Sprintf("-%x", sha256.Sum256([]byte(t.ConfigDir)))[:13]
		}
		return filepath.Join(s.state, backupsDirName, name)
	}
	return ""
}

func (o Options) keepCLIStamp(t Target, stamp string) {
	if f := o.cliStampFile(t); f != "" && os.MkdirAll(filepath.Dir(f), 0o700) == nil {
		_ = os.WriteFile(f, []byte(stamp), 0o600) // best effort: without it only --all removes the entry
	}
}

func (o Options) cliStamp(t Target) string {
	b, _ := os.ReadFile(o.cliStampFile(t))
	return string(b)
}

// mcpFileStamps lists the stamps of the MCP files that still hold our entry, so
// a run that only registered the server is still the last run.
func mcpFileStamps(o Options, targets []Target) []string {
	o.Out, o.Err = nil, nil // mcpUndo reports; this only looks
	var out []string
	for _, t := range targets {
		if t.Mcp == nil {
			continue
		}
		if t.Mcp.Kind == McpViaCLI {
			if _, ok, _ := planClaudeMcpUndo(o, t); ok {
				out = append(out, o.cliStamp(t))
			}
			continue
		}
		plan := PlanMcpJSONUndo
		if t.Mcp.Kind == McpTOMLBlock {
			plan = planCodexMcpUndo
		}
		if p, ok, _ := plan(o, t); ok {
			if b, _ := o.LatestBackup(p.Path); b != "" {
				out = append(out, o.stampOf(p.Path, b))
			}
		}
	}
	return out
}

// inLastRun reports whether the newest backup of path is from the run being undone.
func (o Options) inLastRun(path string) bool {
	b, _ := o.LatestBackup(filepath.Clean(path))
	return b != "" && o.stampOf(filepath.Clean(path), b) == o.lastRun
}
