// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// partProviders is the label of the `providers` tool results, in the
// missing-cost estimate. It is an estimate by name: measured providers results
// are added_mcp rows already in the net and are never owed.
const partProviders = "providers results (estimated, unsized)"

// providersCallsMeasured counts the measured providers results of harness h in
// scope: the added_mcp rows labelled Part providers (a byte count each).
func providersCallsMeasured(evs []execwrap.Event, scope Scope, now time.Time, h string) int {
	n := 0
	for _, ev := range evs {
		if ev.Harness == h && ev.Passthrough == execwrap.PassthroughAdded &&
			ev.Entry == execwrap.EntryAddedMCP && ev.Part == execwrap.PartProviders &&
			inScopeRow(ev, scope, now) {
			n++
		}
	}
	return n
}

// providersOwed is the estimate of the providers results of harness h that the
// log holds no measured row for: (spawns - measured calls) x one estimated
// result, floored at 0. A measured result is already in the net, so it is
// never estimated again. Owed only when Downshift's MCP server ran for the
// harness (a stamped instructions size), since the tool lives in that server.
func providersOwed(evs []execwrap.Event, scope Scope, now time.Time, sz FixedSizes, h string) (int64, bool) {
	per := sizeOf(sz.ProvidersResult, h)
	if per == 0 || sz.Spawns[h] <= 0 || sizeOf(sz.MCPInstructions, h) == 0 {
		return 0, false
	}
	unmeasured := sz.Spawns[h] - providersCallsMeasured(evs, scope, now, h)
	if unmeasured <= 0 {
		return 0, false
	}
	return per * int64(unmeasured), true
}
