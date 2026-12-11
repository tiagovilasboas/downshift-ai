// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// missingCostSizes reads, at the edge, the per-harness facts the missing-cost
// bound needs: installed steering, the MCP server's stamped instruction sizes,
// what the capability table says a child reloads, and the spawns in scope from
// the telemetry log. Called only once a data-quality check flags a missing
// cost, so a healthy log pays no extra read. Unknown home or state dir reads as
// size 0.
func missingCostSizes(scope accounting.Scope, now time.Time) accounting.FixedSizes {
	sz := accounting.FixedSizes{ReloadsPerSpawn: reloadsPerSpawn}
	if home, err := os.UserHomeDir(); err == nil {
		sz.Steering = func(h string) int { return setup.InstalledSteeringBytes(home, h) }
	}
	if dir, err := paths.Join(mcpStampDirName); err == nil {
		sz.MCPInstructions = func(h string) int { return maxMCPStamp(dir, h) }
	}
	if events, err := telemetry.ReadEvents(); err == nil {
		sz.Spawns = accounting.SpawnsByHarness(events, scope, now)
	}
	return sz
}

// reloadsPerSpawn is the capability table's answer for one harness.
func reloadsPerSpawn(harness string) (steering, mcp bool) {
	caps, ok := core.CapsFor(harness)
	if !ok {
		return false, false
	}
	return caps.SubagentLoadsSteering, caps.SubagentLoadsMCPInstructions
}
