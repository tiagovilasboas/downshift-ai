// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

const mcpServersID = "mcp servers"

// checkMCPServerVersions warns when a Downshift MCP server still in use was
// started by a binary older than the installed one. A harness session keeps
// its MCP server for as long as it lives, so after an upgrade the old server
// keeps answering without the logging newer versions added: its results reach
// the model and are not subtracted.
//
// The signal is the stamp each server writes at its first tools/list (the
// instructions stamp, which a release build tags with its version) and that a
// spawn hook refreshes while its session is in use: a stamp touched in the
// last day and written by an older or unversioned binary is a live server of
// an older build. Plain files under the state dir, so it reads the same on
// every OS and scrapes no process table. A dev build gives no verdict.
func checkMCPServerVersions(rep *doctorReport, env doctorEnv) {
	dir, err := paths.Join(mcpStampDirName)
	if err != nil {
		return
	}
	checkMCPServerVersionsIn(rep, env, dir, writerVersion())
}

// checkMCPServerVersionsIn is checkMCPServerVersions with the stamp directory
// and the installed version given ("" for a dev build: no verdict).
func checkMCPServerVersionsIn(rep *doctorReport, env doctorEnv, dir, current string) {
	if current == "" {
		return
	}
	now := time.Now()
	if env.Now != nil {
		now = env.Now()
	}
	older, versions := olderMCPServers(dir, current, now)
	if older == 0 {
		return
	}
	rep.add(doctorCheck{
		ID:     mcpServersID,
		Status: doctorWarn,
		Detail: fmt.Sprintf("%s in use run an older Downshift (%s); this binary is %s: their results and fixed context are not logged",
			plural(older, "MCP server"), strings.Join(versions, ", "), current),
		Fix: "restart the harness sessions so their MCP servers run the new binary",
	})
}

// olderMCPServers counts the stamps touched within accounting.WriterWindow
// that were written by a binary older than current (or by one that stamped no
// version), and lists the versions found ("unversioned" for none). It reads
// the stamps and never touches one.
func olderMCPServers(dir, current string, now time.Time) (int, []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, nil
	}
	n := 0
	seen := map[string]bool{}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil || now.Sub(info.ModTime()) > accounting.WriterWindow {
			continue
		}
		size, v := readStamp(filepath.Join(dir, e.Name()))
		if size == 0 {
			continue
		}
		label := v
		if v == "" {
			label = "unversioned"
		} else if c, ok := compareVersions(v, current); !ok || c >= 0 {
			continue
		}
		n++
		seen[label] = true
	}
	var versions []string
	for v := range seen {
		versions = append(versions, v)
	}
	sort.Strings(versions)
	return n, versions
}
