// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import (
	"math"
	"sort"
	"strings"
)

// MCPServer is an MCP server whose tool definitions sessions carried in full
// (not deferred) and that none of them called.
type MCPServer struct {
	Name     string
	Chars    int // median length of its loaded definitions over the sessions that carried it
	Sessions int // sessions that carried it
}

// UnusedMCP lists the MCP servers (Part.Owner of KindMCPTools) that sessions
// carried and never called: a call is a tool name `mcp__<server>__...` in
// Calls. Downshift's own server is KindOwnTools and never listed. Pass main and
// subagent sessions together. A server carried by fewer than minSessions
// sessions is too little evidence and is not listed (doubt keeps the server):
// its size would stand for one session's turns, not every turn.
// Sorted by Chars, largest first.
func UnusedMCP(sessions []Session, minSessions int) []MCPServer {
	called := map[string]bool{}
	chars := map[string][]float64{}
	withTools := 0
	for _, s := range sessions {
		if len(s.Tools) == 0 {
			continue
		}
		withTools++
		for n, c := range s.Calls {
			if rest, ok := strings.CutPrefix(n, "mcp__"); ok && c > 0 {
				server, _, _ := strings.Cut(rest, "__")
				called[server] = true
			}
		}
		for _, p := range s.Parts {
			if p.Kind == KindMCPTools && p.Owner != "" && p.Chars > 0 {
				chars[p.Owner] = append(chars[p.Owner], float64(p.Chars))
			}
		}
	}
	if withTools == 0 || withTools < minSessions {
		return nil
	}
	var out []MCPServer
	for n, v := range chars {
		if !called[n] && len(v) >= minSessions {
			out = append(out, MCPServer{Name: n, Chars: int(math.Round(median(v))), Sessions: len(v)})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Chars != out[j].Chars {
			return out[i].Chars > out[j].Chars
		}
		return out[i].Name < out[j].Name
	})
	return out
}
