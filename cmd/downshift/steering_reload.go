// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// reloadScopes maps the SessionStart sources after which the harness rebuilt
// the model's context to the Scope of the rows that charge it again. Resume
// and fork are not here: a resume continues the same context (its fixed
// context is already counted once for the session), and a fork carries a new
// session id, which the once-per-session row covers.
var reloadScopes = map[string]string{
	"clear":   execwrap.ScopeClear,
	"compact": execwrap.ScopeCompact,
}

// logFixedContextReload charges again, once per rebuild, the fixed context a
// harness puts back in the model's context after /clear or a compaction: the
// installed steering block, the listing (ListsSkillDescriptions) and the MCP
// server's instructions when a stamp exists, each its own added_fixed_context
// row with Scope clear or compact. Only a harness that declares
// ReloadsContextOnClear is charged. The session id the payload carries may be
// new (the docs do not say whether /clear keeps it), so the MCP size falls
// back to the harness's newest stamp, and the session's once-per-session
// marker is claimed here: the first ordinary hook of a new id then charges
// nothing for the same rebuild. Bytes, harness and session hash only. It
// fails open: any error logs nothing.
func logFixedContextReload(harness, sessionHash, source string) {
	defer func() { _ = recover() }()
	scope := reloadScopes[source]
	if scope == "" || harness == "" || !telemetry.ValidSessionHash(sessionHash) {
		return
	}
	if caps, ok := core.CapsFor(harness); !ok || !caps.ReloadsContextOnClear {
		return
	}
	dir, err := paths.Join(steeringSeenDir)
	if err != nil {
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	steer := setup.InstalledSteeringBytes(home, harness)
	listing := installedListingBytes(home, harness)
	mcp := reloadMCPBytes(harness, sessionHash)
	if steer+listing+mcp <= 0 {
		return
	}
	marker := steeringMarker(dir, harness, sessionHash)
	claimed := claimSteeringMarker(dir, marker)
	if !claimed {
		now := time.Now()
		_ = os.Chtimes(marker, now, now)
	}
	written := false
	for _, r := range []struct {
		part string
		n    int
	}{{"", steer}, {"", mcp}, {execwrap.PartListing, listing}} {
		if r.n > 0 && appendLabeledRow(execwrap.EntryAddedFixedContext, scope, r.part, harness, sessionHash, r.n) == nil {
			written = true
		}
	}
	// Nothing written: give a fresh claim back, so the session's next event
	// can still log its once-per-session rows.
	if claimed && !written {
		_ = os.Remove(marker)
	}
}

// reloadMCPBytes is the instructions size Downshift's MCP server stamped for
// this session, or the harness's newest stamp when the session has none (the
// server keeps the id it started with). 0 when no stamp exists.
func reloadMCPBytes(harness, sessionHash string) int {
	dir, err := paths.Join(mcpStampDirName)
	if err != nil {
		return 0
	}
	if n := readMCPStamp(dir, harness, sessionHash); n > 0 {
		return n
	}
	return newestMCPStamp(dir, harness)
}
