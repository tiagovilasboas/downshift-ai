// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import "github.com/tiagovilasboas/downshift-ai/internal/execwrap"

// recordMCPCut writes the exec row of one cut an MCP tool made to its result.
// The MCP edge hands it to the tools as a callback, so the tools package never
// imports execwrap. The row holds the byte sizes and the tool's family only:
// no tool name, argument or text, and no kept id. The server cannot tell the
// session across harnesses, so the row has none and counts as a direct run.
func recordMCPCut(_ string, raw, emitted int) {
	_ = appendExecRow(execwrap.Result{
		Family: execwrap.FamilyMCPServer, ExitClass: execwrap.ExitClassZero,
		RawBytes: int64(raw), EmittedBytes: int64(emitted), Compacted: true,
	}, "", "unknown", execwrap.EntryMCPTool, nil)
}
