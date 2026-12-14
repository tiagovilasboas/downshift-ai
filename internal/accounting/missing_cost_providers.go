// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

// partProviders is the label of the `providers` tool results, in the
// missing-cost estimate.
const partProviders = "providers results"

// providersOwed is spawns x one providers result for harness h. The result is
// never logged, so this is an estimate. It is owed only when Downshift's MCP
// server ran for the harness (a stamped instructions size), since the tool
// lives in that server.
func providersOwed(sz FixedSizes, h string) (int64, bool) {
	per := sizeOf(sz.ProvidersResult, h)
	if per == 0 || sz.Spawns[h] <= 0 || sizeOf(sz.MCPInstructions, h) == 0 {
		return 0, false
	}
	return per * int64(sz.Spawns[h]), true
}
