// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// logSpawnSteering charges the fixed context a subagent loads again: one
// added_fixed_context row (Scope execwrap.ScopeSpawn) per spawn the shared
// hook runner let through. The row holds the steering block setup installed
// for harness when the harness declares SubagentLoadsSteering, plus the
// instructions of Downshift's MCP server when it declares
// SubagentLoadsMCPInstructions and that server stamped this session
// (mcp_instructions_stamp.go: no stamp, no MCP server, nothing charged). The
// MCP tool definitions are never charged per spawn. A harness that declares
// neither is unknown and gets nothing. The runner calls it on the pre-spawn
// event only (child-end and post-tool events run other commands), so one spawn
// is one row. Bytes, harness and session hash only. It fails open: any error
// logs nothing. Nor is the skill, agent and command listing (PartListing): a
// Claude Code subagent inherits no skills and has no Agent tool, so it is
// charged once per session only.
func logSpawnSteering(harness, sessionHash string, spawns int) {
	defer func() { _ = recover() }()
	if harness == "" || spawns <= 0 {
		return
	}
	n := spawnFixedBytes(harness, sessionHash)
	for i := 0; i < spawns && n > 0; i++ {
		if appendScopedRow(execwrap.EntryAddedFixedContext, execwrap.ScopeSpawn, harness, sessionHash, n) != nil {
			return
		}
	}
}

// spawnFixedBytes is what one child of harness loads again of Downshift's
// fixed context, from the capability table, the installed steering and the
// session's MCP stamp. 0 when nothing is known to reload.
func spawnFixedBytes(harness, sessionHash string) int {
	caps, ok := core.CapsFor(harness)
	if !ok {
		return 0
	}
	n := 0
	if caps.SubagentLoadsSteering {
		if home, err := os.UserHomeDir(); err == nil {
			n += setup.InstalledSteeringBytes(home, harness)
		}
	}
	if caps.SubagentLoadsMCPInstructions && sessionHash != "" {
		if dir, err := paths.Join(mcpStampDirName); err == nil {
			n += readMCPStamp(dir, harness, sessionHash)
		}
	}
	return n
}
