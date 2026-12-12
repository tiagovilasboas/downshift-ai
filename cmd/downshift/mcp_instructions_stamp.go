// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// The MCP instructions stamp: the one fact the spawn hook needs about
// Downshift's MCP server and cannot compute itself. The instructions depend on
// the worker mode the server resolves from its own environment and directory,
// and only a session whose server answered tools/list has them in context. So
// the server writes, at its first tools/list, one tiny file per harness and
// session holding the instructions' byte count (no text, no path); the hook
// reads the file of its own session. No file means no MCP server in that
// session, and nothing is charged.
//
// A stamp written by a release build also holds the writing binary's version
// after the size ("897 v0.33.8"), so doctor can tell a server still running an
// older binary (checkMCPServerVersions). A stamp with no version was written by
// a dev build or by a release that predates this field.

// mcpStampDirName is the stamps' directory under the state dir.
const mcpStampDirName = "mcp-instructions"

// mcpStampMaxAge is how long a stamp is kept since it was written or last
// read by a spawn; older ones are pruned when the server writes a new one.
const mcpStampMaxAge = 14 * 24 * time.Hour

// mcpStampMaxBytes bounds a stamped size: a larger value is not trusted.
const mcpStampMaxBytes = 1 << 16

// mcpStampName is the file name of one harness and hashed session, "" when
// either is unusable as a name.
func mcpStampName(harness, session string) string {
	name := harness + "." + session
	if harness == "" || harness == "unknown" || session == "" || filepath.Base(name) != name || strings.ContainsAny(name, `/\:`) {
		return ""
	}
	return name
}

// stampMCPInstructions records, for the session the server can attribute
// client to, the byte count of the instructions it sent. Best effort.
func stampMCPInstructions(client string, n int) {
	if isDoctorProbeClient(client) {
		return
	}
	harness, session := mcpAddedOwner(client, os.Getenv)
	dir, err := paths.Join(mcpStampDirName)
	if err != nil {
		return
	}
	_ = writeMCPStampV(dir, harness, session, n, writerVersion(), time.Now())
}

// writeMCPStamp writes a stamp with no version.
func writeMCPStamp(dir, harness, session string, n int, now time.Time) error {
	return writeMCPStampV(dir, harness, session, n, "", now)
}

// writeMCPStampV writes the stamp atomically and prunes stale ones. version is
// recorded only when it is a plain version string.
func writeMCPStampV(dir, harness, session string, n int, version string, now time.Time) error {
	name := mcpStampName(harness, session)
	if name == "" || n <= 0 || n > mcpStampMaxBytes {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	pruneMCPStamps(dir, now)
	tmp, err := os.CreateTemp(dir, ".stamp-*")
	if err != nil {
		return err
	}
	body := strconv.Itoa(n)
	if saneStampVersion(version) {
		body += " " + version
	}
	_, werr := tmp.WriteString(body)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(tmp.Name())
		return os.ErrInvalid
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, name)); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

// pruneMCPStamps removes stamps older than mcpStampMaxAge.
func pruneMCPStamps(dir string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > mcpStampMaxAge {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// readMCPStamp is the stamped byte count of one harness and session, 0 when
// there is none or it is not a sane number. The spawn hook reads it, so a
// found stamp gets its mtime refreshed: a session that keeps spawning keeps
// its stamp past mcpStampMaxAge, and only idle ones are pruned.
func readMCPStamp(dir, harness, session string) int {
	name := mcpStampName(harness, session)
	if name == "" {
		return 0
	}
	path := filepath.Join(dir, name)
	n := stampSize(path)
	if n > 0 {
		now := time.Now()
		_ = os.Chtimes(path, now, now)
	}
	return n
}

// newestMCPStamp is the size in the most recently written or read stamp of a
// harness, 0 when none. It never touches a file.
func newestMCPStamp(dir, harness string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	best, at := 0, time.Time{}
	for _, e := range entries {
		session, ok := strings.CutPrefix(e.Name(), harness+".")
		if !ok || mcpStampName(harness, session) == "" {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.ModTime().After(at) {
			continue
		}
		if n := stampSize(filepath.Join(dir, e.Name())); n > 0 {
			best, at = n, info.ModTime()
		}
	}
	return best
}
