// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strconv"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// partMCPResults is the label of the results Downshift's MCP server sent the
// model, in the missing-cost estimate.
const partMCPResults = "MCP results"

// mcpResultsOwed is the MCP-results part of the missing-cost estimate. It is
// owed when Downshift's MCP server answered in scope (an mcp_tool row, or
// calls > 0 plan and delegate calls in the telemetry log) while the log holds
// no added_mcp row at all: those results reached the model and were never
// counted (the server ran an older binary, or its logging never fired).
//
// Sized bytes are only what the log measured: the emitted bytes of the
// mcp_tool rows in scope. The plan and delegate calls carry no byte count and
// the other tools (providers, apply, status) record nothing, so those results
// are left unsized (unsizedCalls) and never guessed.
func mcpResultsOwed(evs []execwrap.Event, scope Scope, now time.Time, calls int) (sized int64, unsizedCalls int, owed bool) {
	rows := 0
	for _, ev := range evs {
		if ev.Passthrough == execwrap.PassthroughAdded && ev.Entry == execwrap.EntryAddedMCP {
			return 0, 0, false
		}
		if ev.Entry == execwrap.EntryMCPTool && inScopeRow(ev, scope, now) {
			rows++
			sized += ev.EmittedBytes
		}
	}
	if calls < 0 {
		calls = 0
	}
	return sized, calls, rows > 0 || calls > 0
}

// unsizedMCPResults names the calls whose result size the log does not hold.
func unsizedMCPResults(calls int) string {
	if calls == 1 {
		return "MCP results of 1 plan or delegate call"
	}
	return "MCP results of " + strconv.Itoa(calls) + " plan or delegate calls"
}
