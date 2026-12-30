// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import (
	"math"
	"strings"
)

// MCPLoad is what one MCP server costs and how much it is used.
type MCPLoad struct {
	Name     string
	Chars    int // median per turn: definitions loaded in full, names of the on-demand tools
	OnDemand int // most tools a session listed by name only
	Sessions int // sessions that carried it
	Called   int // sessions that called it
}

// MCPLoads lists the MCP servers carried in at least minSessions sessions, used
// or not, largest first. Downshift's own server is left out. Fewer than
// minSessions sessions with a tool list is too little evidence: none is listed.
func MCPLoads(sessions []Session, minSessions int) []MCPLoad {
	withTools, _, called := collectMCPUsage(sessions)
	if withTools == 0 || withTools < minSessions {
		return nil
	}
	chars := map[string][]float64{}
	onDemand := map[string]int{}
	for _, s := range sessions {
		size, names := map[string]int{}, map[string]int{}
		for _, t := range s.Tools {
			if !t.MCP || t.Own {
				continue
			}
			server, _, _ := strings.Cut(strings.TrimPrefix(t.Name, "mcp__"), "__")
			if t.Deferred {
				size[server] += len(t.Name) + 1
				names[server]++
			} else {
				size[server] += t.Chars
			}
		}
		for n, c := range size {
			chars[n] = append(chars[n], float64(c))
			onDemand[n] = max(onDemand[n], names[n])
		}
	}
	var out []MCPLoad
	for n, v := range chars {
		if len(v) >= minSessions {
			out = append(out, MCPLoad{Name: n, Chars: int(math.Round(median(v))), OnDemand: onDemand[n], Sessions: len(v), Called: called[n]})
		}
	}
	sortMCPByChars(out, func(l MCPLoad) (int, string) { return l.Chars, l.Name })
	return out
}
