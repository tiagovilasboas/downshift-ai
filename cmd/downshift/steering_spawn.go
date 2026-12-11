// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// logSpawnSteering charges the steering block a subagent loads again: one
// added_fixed_context row (Scope execwrap.ScopeSpawn) per spawn the shared
// hook runner let through, sized as the block setup installed for harness.
// Only a harness that declares SubagentLoadsSteering is charged; the others
// are unknown and get nothing. The MCP server's instructions and tool
// definitions are not charged here: what a child loads of them, and the
// worker mode that sizes the instructions, are not knowable from the hook.
// Nor is the skill, agent and command listing (PartListing): a Claude Code
// subagent inherits no skills and has no Agent tool, so it is charged once
// per session only.
// The runner calls it on the pre-spawn event only (child-end and post-tool
// events run other commands), so one spawn is one row. Bytes, harness and
// session hash only. It fails open: any error logs nothing.
func logSpawnSteering(harness, sessionHash string, spawns int) {
	defer func() { _ = recover() }()
	if harness == "" || spawns <= 0 {
		return
	}
	if caps, ok := core.CapsFor(harness); !ok || !caps.SubagentLoadsSteering {
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	n := setup.InstalledSteeringBytes(home, harness)
	for i := 0; i < spawns && n > 0; i++ {
		if appendScopedRow(execwrap.EntryAddedFixedContext, execwrap.ScopeSpawn, harness, sessionHash, n) != nil {
			return
		}
	}
}
