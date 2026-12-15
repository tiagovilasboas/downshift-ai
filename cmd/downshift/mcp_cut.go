// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// recordMCPCut writes the exec row of one cut an MCP tool made to external
// worker content. The MCP edge hands it to the tools as a callback, so the
// tools package never imports execwrap. The row holds the byte sizes and the
// tool's family only: no tool name, argument or text, and no kept id. Harness
// and session come from the client the same way the added rows get them, so a
// known client's cut counts for its session; an unknown one stays a direct run.
func recordMCPCut(_, client string, raw, emitted int) {
	if isDoctorProbeClient(client) {
		return
	}
	harness, session := mcpAddedOwner(client, os.Getenv)
	_ = appendExecRow(execwrap.Result{
		Family: execwrap.FamilyMCPServer, ExitClass: execwrap.ExitClassZero,
		RawBytes: int64(raw), EmittedBytes: int64(emitted), Compacted: true,
	}, session, harness, execwrap.EntryMCPTool, nil)
}
