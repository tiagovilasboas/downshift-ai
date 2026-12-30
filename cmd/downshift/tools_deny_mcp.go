// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

// mcpRowsShown bounds the servers printed; --json carries all of them.
const mcpRowsShown = 10

// mcpDenyMinChars keeps servers that weigh next to nothing out of the deny
// list: removing them saves a few tokens and can switch off a harness helper.
const mcpDenyMinChars = 1000

const mcpNameChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

// mcpLoadRow is one MCP server's weight and use. Only a server no session called
// can be denied, and only when the user asks with --mcp: connecting it was
// their choice.
type mcpLoadRow struct {
	Name     string `json:"name"`
	Chars    int    `json:"chars"`
	Tokens   int64  `json:"tokens,omitempty"`
	OnDemand int    `json:"on_demand_tools,omitempty"`
	Sessions int    `json:"sessions"`
	Called   int    `json:"called_sessions"`
	Deny     string `json:"deny,omitempty"` // the entry that would remove it
}

func mcpRows(ev unusedEvidence, caps core.HarnessCapabilities) []mcpLoadRow {
	var rows []mcpLoadRow
	for _, l := range ev.mcp {
		r := mcpLoadRow{Name: l.Name, Chars: l.Chars, Tokens: perTurnTokens(l.Chars, ev.charsPerToken), OnDemand: l.OnDemand, Sessions: l.Sessions, Called: l.Called}
		if l.Called == 0 && l.Chars >= mcpDenyMinChars {
			r.Deny = mcpDenyEntry(caps, l.Name)
		}
		rows = append(rows, r)
	}
	return rows
}

// unusedServers are the deny entries of the servers no session called.
func unusedServers(loads []fixedcontext.MCPLoad, caps core.HarnessCapabilities) []fixedcontext.Candidate {
	var out []fixedcontext.Candidate
	for _, l := range loads {
		if e := mcpDenyEntry(caps, l.Name); l.Called == 0 && l.Chars >= mcpDenyMinChars && e != "" {
			out = append(out, fixedcontext.Candidate{Name: e, Chars: l.Chars, Sessions: l.Sessions})
		}
	}
	return out
}

// mcpDenyEntry is the deny entry of one server; "" when the harness has none
// or the name holds anything but a tool-name character: a wildcard read from a
// log would deny every server.
func mcpDenyEntry(caps core.HarnessCapabilities, server string) string {
	if caps.ToolDenyMCPPattern == "" || strings.ContainsFunc(server, func(r rune) bool { return !strings.ContainsRune(mcpNameChars, r) }) {
		return ""
	}
	return fmt.Sprintf(caps.ToolDenyMCPPattern, server)
}

func perTurnText(chars int, tokens int64) string {
	if tokens > 0 {
		return fmt.Sprintf("≈%d tokens", tokens)
	}
	return fmt.Sprintf("%d characters", chars)
}

func showMCPRows(o toolsDenyOptions, rows []mcpLoadRow) {
	if len(rows) == 0 {
		return
	}
	o.outf("  MCP servers, by size per turn:\n")
	unused := 0
	for i, r := range rows {
		if r.Deny != "" {
			unused++
		}
		if i >= mcpRowsShown {
			continue
		}
		o.outf("  %-24s %s per turn, called in %d of %s\n", r.Name, perTurnText(r.Chars, r.Tokens), r.Called, plural(r.Sessions, "session"))
	}
	if n := len(rows) - mcpRowsShown; n > 0 {
		o.outf("  and %d smaller (--json lists all)\n", n)
	}
	if unused > 0 && !o.MCP {
		o.outf("  %s never called; add --mcp to deny what no session called\n", plural(unused, "server"))
	}
}

// unusedMCPRow warns when the MCP servers no session called, and not denied
// yet, weigh enough to matter. A partial read finds nothing.
func unusedMCPRow(harness string, ev unusedEvidence, caps core.HarnessCapabilities, home string) (doctorCheck, bool) {
	if ev.truncated {
		return doctorCheck{}, false
	}
	left := notYetDenied(unusedServers(ev.mcp, caps), caps, home)
	total := 0
	names := make([]string, len(left))
	for i, c := range left {
		total += c.Chars
		names[i] = c.Name
	}
	if total < rareMCPMinChars {
		return doctorCheck{}, false
	}
	return doctorCheck{ID: "unused-mcp-servers", Harness: harness, Status: doctorWarn,
		Detail: fmt.Sprintf("%s loaded but never called in %d sessions (%d days): %s per turn. %s",
			plural(len(left), "MCP server"), ev.sessions, fixedContextDays, perTurnText(total, perTurnTokens(total, ev.charsPerToken)), strings.Join(names, ", ")),
		Fix: "downshift tools deny-unused --scope user --mcp --dry-run shows each one; keep the servers you still want, turn off the others there or in the harness's own MCP settings",
	}, true
}
