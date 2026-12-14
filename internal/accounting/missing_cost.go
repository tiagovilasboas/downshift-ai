// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// FixedSizes are the per-harness facts the missing-cost estimate needs. The
// cmd edge reads them (installed steering and listing, the MCP server's
// stamps, the capability table, spawn counts from telemetry), so accounting
// touches no HOME, setup or core. A nil func or map reads as 0 or false.
type FixedSizes struct {
	// Steering is the steering block bytes installed for a harness.
	Steering func(harness string) int
	// Listing is what the harness lists up front of Downshift's installed
	// skills, agents and commands; 0 on a harness that lists none.
	Listing func(harness string) int
	// MCPSession is the estimated once-per-session fixed context of
	// Downshift's MCP server for a session of the harness with no row of its
	// own; 0 when the harness's MCP rows cannot be tied to a session or no
	// size is known.
	MCPSession func(harness string) int
	// MCPInstructions is the largest instructions size Downshift's MCP server
	// stamped for a harness.
	MCPInstructions func(harness string) int
	// ProvidersResult is the estimated bytes of one `providers` tool result
	// for a harness; 0 when unknown. Used only for the spawns with no measured
	// providers row (added_mcp, Part providers): the server's instructions ask
	// for a call before every spawn.
	ProvidersResult func(harness string) int
	// ReloadsPerSpawn says what a subagent of the harness loads again.
	ReloadsPerSpawn func(harness string) (steering, mcp bool)
	// Spawns is the count of spawns let through in scope, per harness.
	Spawns map[string]int
	// MCPCalls is the plan and delegate calls Downshift's MCP server recorded
	// in scope (MCPCallsInScope); their result sizes are not logged.
	MCPCalls int
}

// MissingCost is the estimate of Downshift's own fixed context the log holds
// no row for. Never subtracted from the measured net.
type MissingCost struct {
	UpperBytes int64
	// Parts names what the estimate covers ("steering", "skill and agent
	// listing", "MCP instructions").
	Parts []string
	// OlderBytes is the part of UpperBytes owed by sessions an older
	// Downshift logged (olderSessions): they can never get rows.
	OlderBytes int64
	// Unsized names costs the estimate knows exist but cannot size (the log
	// holds no byte count): never put in UpperBytes, never guessed.
	Unsized []string
}

// MissingCostUpper estimates the fixed context missing from the net once a
// data-quality check says a cost is missing (flagged: AddedNeverLogged is not
// empty, or the hooks run an older or unversioned binary). Per hooked session
// in scope, a session counting as covered only by its own rows (another
// session's row, even a later one, covers nothing):
//
//   - steering and MCP fixed context: the parts it has fewer main
//     added_fixed_context rows for, largest first;
//   - the listing, when it has no row of Part listing.
//
// Per harness: spawns × (steering if reloaded + MCP instructions if
// reloaded), minus the per-spawn bytes already logged in scope, floored at 0.
//
// An estimate, not a bound: it assumes every session and spawn had the MCP
// server (overstates), but sizes the MCP part by its stamped instructions
// without the tool definitions and sees only sessions with a hook row
// (understates). The MCP results part (mcpResultsOwed) holds only the bytes
// the log measured; the rest is named in Unsized. Zero and no parts when not
// flagged or nothing is owed.
func MissingCostUpper(evs []execwrap.Event, scope Scope, now time.Time, flagged bool, sz FixedSizes) MissingCost {
	if !flagged {
		return MissingCost{}
	}
	covered := sessionFixedCoverage(evs)
	older := olderSessions(evs)
	sessions := map[string]map[string]bool{}
	spawnLogged := map[string]int64{}
	for _, ev := range evs {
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
	parts := map[string]bool{}
	for h := range harnesses {
		steer := sizeOf(sz.Steering, h)
		mcpSession, listing := sizeOf(sz.MCPSession, h), sizeOf(sz.Listing, h)
		for s := range sessions[h] {
			for _, p := range sessionOwed(covered[sessionKey{h, s}], steer, mcpSession, listing) {
				out.UpperBytes += p.bytes
				parts[p.label] = true
				if older[sessionKey{h, s}] {
					out.OlderBytes += p.bytes
				}
			}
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
			parts[partSteering] = parts[partSteering] || (reS && steer > 0)
			parts[partMCP] = parts[partMCP] || (reM && mcp > 0)
		}
	}
	for h := range harnesses {
		if n, ok := providersOwed(evs, scope, now, sz, h); ok {
			out.UpperBytes += n
			parts[partProviders] = true
		}
	}
	if sized, calls, owed := mcpResultsOwed(evs, scope, now, sz.MCPCalls); owed {
		out.UpperBytes += sized
		parts[partMCPResults] = true
		if calls > 0 {
			out.Unsized = append(out.Unsized, unsizedMCPResults(calls))
		}
	}
	for _, p := range []string{partSteering, partListing, partMCP, partMCPResults, partProviders} {
		if parts[p] {
			out.Parts = append(out.Parts, p)
		}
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

// MissingCostNote is the one sentence for the estimate, "" for none.
func MissingCostNote(m MissingCost) string {
	if m.UpperBytes <= 0 {
		if len(m.Unsized) == 0 {
			return ""
		}
		return "Not sized: " + strings.Join(m.Unsized, ", ") + " (no byte count is logged); the measured net may be lower by their size, which is not subtracted."
	}
	note := "Estimated: the measured net may be ~" + FormatBytes(m.UpperBytes) +
		" lower once Downshift's own context is logged here (" + strings.Join(m.Parts, ", ") +
		": not yet logged); an estimate, not subtracted from the measured net."
	if len(m.Unsized) > 0 {
		note += " Not in that figure (no byte count is logged): " + strings.Join(m.Unsized, ", ") + "."
	}
	switch {
	case m.OlderBytes*2 > m.UpperBytes:
		note += " Most of it is from sessions logged by an older Downshift, which can never get these rows; it shrinks as they leave the window."
	case m.OlderBytes > 0:
		note += " Part of it is from sessions logged by an older Downshift, which can never get these rows; it shrinks as they leave the window."
	}
	return note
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

// MCPCallsInScope counts the plan and delegate calls Downshift's MCP server
// recorded in scope (telemetry.OutcomeMCPTool): each returned a result to the
// model. The records carry no session, so a session scope counts none.
func MCPCallsInScope(events []telemetry.Event, scope Scope, now time.Time) int {
	n := 0
	for _, ev := range events {
		if ev.Outcome == telemetry.OutcomeMCPTool && inScopeRow(execwrap.Event{TS: ev.Timestamp, Session: ev.SessionID}, scope, now) {
			n++
		}
	}
	return n
}
