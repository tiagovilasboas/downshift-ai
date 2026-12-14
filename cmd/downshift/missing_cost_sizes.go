// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// missingCostSizes reads, at the edge, the per-harness facts the missing-cost
// estimate needs: installed steering and listing, the MCP server's stamped
// instruction sizes, what the capability table says a child reloads, and the
// spawns in scope from
// the telemetry log. Called only once a data-quality check flags a missing
// cost, so a healthy log pays no extra read. Unknown home or state dir reads as
// size 0.
func missingCostSizes(scope accounting.Scope, now time.Time) accounting.FixedSizes {
	sz := accounting.FixedSizes{ReloadsPerSpawn: reloadsPerSpawn}
	if home, err := os.UserHomeDir(); err == nil {
		sz.Steering = func(h string) int { return setup.InstalledSteeringBytes(home, h) }
		sz.Listing = func(h string) int { return installedListingBytes(home, h) }
	}
	sz.ProvidersResult = providersResultBytes
	if dir, err := paths.Join(mcpStampDirName); err == nil {
		sz.MCPInstructions = func(h string) int { return maxMCPStamp(dir, h) }
		sz.MCPSession = func(h string) int { return mcpSessionBytes(dir, h) }
	}
	if events, err := telemetry.ReadEvents(); err == nil {
		sz.Spawns = accounting.SpawnsByHarness(events, scope, now)
		sz.MCPCalls = accounting.MCPCallsInScope(events, scope, now)
	}
	return sz
}

// mcpCallsEvidence is the plan and delegate calls in scope that prove
// Downshift's MCP server ran (accounting.AddedNeverLoggedWith). It reads the
// telemetry log only when the exec log holds no added_mcp row at all, the one
// case the count can change the answer, so a healthy log pays no extra read.
func mcpCallsEvidence(evs []execwrap.Event, scope accounting.Scope, now time.Time) int {
	for _, ev := range evs {
		if ev.Passthrough == execwrap.PassthroughAdded && ev.Entry == execwrap.EntryAddedMCP {
			return 0
		}
	}
	events, err := telemetry.ReadEvents()
	if err != nil {
		return 0
	}
	return accounting.MCPCallsInScope(events, scope, now)
}

// mcpSessionBytes is the per-session MCP fixed context charged to a session of
// harness with no row of its own: the largest stamped instructions size (the
// tool definitions are not stamped, so it understates), and 0 when the
// harness declares no MCPSessionEnv, since its MCP rows carry no session and
// no session could ever count as covered.
func mcpSessionBytes(dir, harness string) int {
	if caps, ok := core.CapsFor(harness); !ok || caps.MCPSessionEnv == "" {
		return 0
	}
	return maxMCPStamp(dir, harness)
}

// reloadsPerSpawn is the capability table's answer for one harness.
func reloadsPerSpawn(harness string) (steering, mcp bool) {
	caps, ok := core.CapsFor(harness)
	if !ok {
		return false, false
	}
	return caps.SubagentLoadsSteering, caps.SubagentLoadsMCPInstructions
}
