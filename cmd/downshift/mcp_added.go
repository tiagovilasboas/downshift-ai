// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// isDoctorProbeClient reports whether the MCP client is `downshift doctor`'s own
// probe: nothing it receives reaches a model, so the server logs no added row
// and writes no instructions stamp for it.
func isDoctorProbeClient(client string) bool {
	return strings.TrimSpace(client) == mcpDoctorClientName
}

// recordMCPAdded writes the added-context row of one result a Downshift MCP
// tool returned to the model (internal/mcp/tools.WithAdded hands it in, so the
// tools package never imports the ledger). The row holds the byte count only:
// no tool arguments, text or path. It is not an exec cut, so it counts in the
// headline total (hook side), never in the direct bucket.
func recordMCPAdded(tool, client string, n int) {
	if isDoctorProbeClient(client) {
		return
	}
	harness, session := mcpAddedOwner(client, os.Getenv)
	if tool == "providers" {
		_ = appendPartRow(execwrap.EntryAddedMCP, execwrap.PartProviders, harness, session, n)
		return
	}
	_ = appendAddedRow(execwrap.EntryAddedMCP, harness, session, n)
}

// mcpToolNameOverhead is the per-tool bytes a deferred listing costs beyond
// the name itself (separator and list framing).
const mcpToolNameOverhead = 4

// mcpFixedCharge is the bytes of MCP-init context to charge a client. A
// harness that defers tool schemas loads only the instructions and the tool
// names; any other client, known or not, is charged the full size.
func mcpFixedCharge(client string, full, instructions int, toolNames []string) int {
	if !mcpDefersSchemas(client) {
		return full
	}
	n := instructions
	for _, name := range toolNames {
		n += len(name) + mcpToolNameOverhead
	}
	if n > full {
		return full
	}
	return n
}

// mcpDefersSchemas reads MCPDefersToolSchemas of the harness the client names.
func mcpDefersSchemas(client string) bool {
	client = strings.TrimSpace(client)
	for _, h := range core.AllHarnessCaps() {
		for _, name := range h.Caps.MCPClientNames {
			if client != "" && strings.EqualFold(name, client) {
				return h.Caps.MCPDefersToolSchemas
			}
		}
	}
	return false
}

// recordMCPFixed logs the fixed context the server sent a client at its
// initialization (instructions and tool definitions) as added context, once
// per session, with the same harness and session the server can know. A row
// the server cannot attribute to a harness is skipped; a known harness that
// exposes no session id (Codex) still pays, sessionless.
func recordMCPFixed(client string, n int) {
	if isDoctorProbeClient(client) {
		return
	}
	harness, session := mcpAddedOwner(client, os.Getenv)
	if harness == "unknown" || n <= 0 {
		return
	}
	// The transport deduplicates tools/list per connection. Reconnecting
	// the same session must not charge the fixed context a second time.
	// A sessionless client can only be counted per connection.
	if session == "" {
		_ = appendAddedRow(execwrap.EntryAddedFixedContext, harness, session, n)
		return
	}
	dir, err := paths.Join(steeringSeenDir)
	if err != nil {
		return
	}
	marker := steeringMarker(dir, "mcp:"+harness, session)
	if !claimSteeringMarker(dir, marker) {
		return
	}
	if appendAddedRow(execwrap.EntryAddedFixedContext, harness, session, n) != nil {
		_ = os.Remove(marker)
	}
}

// mcpAddedOwner names the harness and hashed session of an MCP result from
// what the server can truthfully know: the client's clientInfo.name, matched
// against HarnessCapabilities.MCPClientNames, and the session variable that
// harness declares in MCPSessionEnv, read from the server's own environment.
// An unmatched client is "unknown"; a harness with no MCPSessionEnv, or an
// unset or malformed value, leaves the session empty.
func mcpAddedOwner(client string, getenv func(string) string) (harness, session string) {
	client = strings.TrimSpace(client)
	if client == "" {
		return "unknown", ""
	}
	for _, h := range core.AllHarnessCaps() {
		for _, name := range h.Caps.MCPClientNames {
			if !strings.EqualFold(name, client) {
				continue
			}
			if h.Caps.MCPSessionEnv != "" {
				session = telemetry.HashSessionID(getenv(h.Caps.MCPSessionEnv))
			}
			return h.Harness, session
		}
	}
	return "unknown", ""
}
