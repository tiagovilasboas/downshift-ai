// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import "github.com/tiagovilasboas/downshift-ai/internal/execwrap"

// recordMCPAdded writes the added-context row of one result a Downshift MCP
// tool returned to the model (internal/mcp/tools.WithAdded hands it in, so the
// tools package never imports the ledger). The row holds the byte count only:
// no tool arguments, text or path. The server knows neither the session nor the
// harness that started it, so the row has neither; it is not an exec cut, so
// it counts in the headline total (hook side), never in the direct bucket, and
// files under the unknown harness like the cut row.
func recordMCPAdded(_ string, n int) {
	_ = appendAddedRow(execwrap.EntryAddedMCP, "unknown", "", n)
}
