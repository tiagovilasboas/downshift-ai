// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// FixedSizes are the per-harness facts the missing-cost bound needs. The cmd
// edge reads them (installed steering, the MCP server's stamps, the capability
// table, spawn counts from telemetry), so accounting touches no HOME, setup or
// core. A nil func or map reads as 0 or false.
type FixedSizes struct {
	// Steering is the steering block bytes installed for a harness.
	Steering func(harness string) int
	// MCPInstructions is the largest instructions size Downshift's MCP server
	// stamped for a harness.
	MCPInstructions func(harness string) int
	// ReloadsPerSpawn says what a subagent of the harness loads again.
	ReloadsPerSpawn func(harness string) (steering, mcp bool)
	// Spawns is the count of spawns let through in scope, per harness.
	Spawns map[string]int
}

// MissingCost is the estimated upper bound of Downshift's own fixed context
// the log holds no row for. Never subtracted from the measured net.
type MissingCost struct {
	UpperBytes int64
	// Parts names what the bound covers ("steering", "MCP instructions").
	Parts []string
}

// MissingCostUpper bounds, from above, the fixed context missing from the net
// once a data-quality check says a cost is missing (flagged: AddedNeverLogged
// is not empty, or the hooks run an older or unversioned binary). Per harness
// with hooked sessions or spawns in scope:
//
//   - steering never logged for the harness (no added_fixed_context row at
//     all): installed steering × its hooked sessions in scope;
//   - per spawn: spawns × (steering if reloaded + MCP instructions if
//     reloaded), minus the per-spawn bytes already logged in scope, floored
//     at 0.
//
// It assumes every spawn had the MCP server, so it can only overstate. Zero
// and no parts when not flagged or nothing is owed.
func MissingCostUpper(evs []execwrap.Event, scope Scope, now time.Time, flagged bool, sz FixedSizes) MissingCost {
	if !flagged {
		return MissingCost{}
	}
	fixedFor := map[string]bool{}
	sessions := map[string]map[string]bool{}
	spawnLogged := map[string]int64{}
	for _, ev := range evs {
		if ev.Passthrough == execwrap.PassthroughAdded && ev.Entry == execwrap.EntryAddedFixedContext {
			fixedFor[ev.Harness] = true
		}
		if ev.Harness == "" || !inScopeRow(ev, scope, now) {
			continue
		}
		if ev.Passthrough == execwrap.PassthroughAdded && ev.Entry == execwrap.EntryAddedFixedContext && ev.Scope == execwrap.ScopeSpawn {
			spawnLogged[ev.Harness] += ev.AddedBytes
		}
		if (ev.Entry == execwrap.EntryHook || ev.Entry == execwrap.EntryPostToolUse) && ev.Session != "" {
			if sessions[ev.Harness] == nil {
				sessions[ev.Harness] = map[string]bool{}
			}
			sessions[ev.Harness][ev.Session] = true
		}
	}
	harnesses := map[string]bool{}
	for h := range sessions {
		harnesses[h] = true
	}
	for h := range sz.Spawns {
		harnesses[h] = true
	}
	var out MissingCost
	steeringPart, mcpPart := false, false
	for h := range harnesses {
		steer := sizeOf(sz.Steering, h)
		if !fixedFor[h] && steer > 0 && len(sessions[h]) > 0 {
			out.UpperBytes += steer * int64(len(sessions[h]))
			steeringPart = true
		}
		var per int64
		reS, reM := false, false
		if sz.ReloadsPerSpawn != nil {
			reS, reM = sz.ReloadsPerSpawn(h)
		}
		mcp := sizeOf(sz.MCPInstructions, h)
		if reS {
			per += steer
		}
		if reM {
			per += mcp
		}
		if owed := per*int64(sz.Spawns[h]) - spawnLogged[h]; owed > 0 {
			out.UpperBytes += owed
			steeringPart = steeringPart || (reS && steer > 0)
			mcpPart = mcpPart || (reM && mcp > 0)
		}
	}
	if steeringPart {
		out.Parts = append(out.Parts, "steering")
	}
	if mcpPart {
		out.Parts = append(out.Parts, "MCP instructions")
	}
	return out
}

// sizeOf is f(h) as int64, 0 for a nil func or a negative size.
func sizeOf(f func(string) int, h string) int64 {
	if f == nil {
		return 0
	}
	if n := f(h); n > 0 {
		return int64(n)
	}
	return 0
}

// MissingCostNote is the one sentence for an estimated bound, "" for none.
func MissingCostNote(m MissingCost) string {
	if m.UpperBytes <= 0 {
		return ""
	}
	return "Estimated: the measured net may be up to ~" + FormatBytes(m.UpperBytes) +
		" lower once Downshift's own context is logged here (" + strings.Join(m.Parts, ", ") +
		": not yet logged); an upper bound, not subtracted from the measured net."
}

// SpawnsByHarness counts the spawn decisions in scope a child started from,
// per harness: decision rows (Entry set) that were not blocked.
func SpawnsByHarness(events []telemetry.Event, scope Scope, now time.Time) map[string]int {
	out := map[string]int{}
	for _, ev := range events {
		if ev.Entry == "" || ev.Harness == "" || telemetry.SpawnStateOf(ev) == telemetry.StateBlocked {
			continue
		}
		if !inScopeRow(execwrap.Event{TS: ev.Timestamp, Session: ev.SessionID}, scope, now) {
			continue
		}
		out[ev.Harness]++
	}
	return out
}
