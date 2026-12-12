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
// ReloadsContextOnClear is charged. /clear starts a new session id (see
// reloadMCPBytes), so the session's once-per-session marker is claimed here:
// the first ordinary hook of the new id then charges nothing for the same
// rebuild. Bytes, harness and session hash only. It fails open: any error
// logs nothing.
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
	mcp := reloadMCPBytes(harness, sessionHash, source)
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
// this session; 0 when no stamp exists. Claude Code re-sends the MCP server
// instructions after a rebuild (verified, owner transcripts, Claude Code
// 2.1.328: an mcp_instructions_delta re-adding them follows 424 of 427
// compact_boundary records, with downshift among the added names in 414).
//
// compact keeps the session id (verified, same transcripts: the turns on
// both sides of all 427 boundaries share it), so only the session's own stamp
// counts: borrowing another session's could charge up to its whole size for
// a session whose server never stamped.
//
// clear starts a new id (verified in the 2.1.328 binary: the /clear path
// calls regenerateSessionId and resets CLAUDE_CODE_SESSION_ID only in its own
// process; it reconnects no MCP server but the IDE one). The Downshift server
// thus keeps the old id and its stamp stays under it, so the new id has none
// and clear falls back to the harness's newest stamp (inferred to be the
// cleared session's, or one of the same build; no /clear in the transcripts
// confirms it end to end). A compaction after a /clear has no own stamp and
// charges no MCP bytes: doubt stays on not over-charging.
func reloadMCPBytes(harness, sessionHash, source string) int {
	dir, err := paths.Join(mcpStampDirName)
	if err != nil {
		return 0
	}
	if n := readMCPStamp(dir, harness, sessionHash); n > 0 || source != "clear" {
		return n
	}
	return newestMCPStamp(dir, harness)
}
