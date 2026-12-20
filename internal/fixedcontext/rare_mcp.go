// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import (
	"math"
	"sort"
	"strings"
)

// MCPServerUsage is an MCP server whose tool definitions sessions carried in
// full (not deferred) and that was called only rarely.
type MCPServerUsage struct {
	Name           string
	Chars          int
	Sessions       int
	CalledSessions int
	Calls          int
}

// RareMCP lists MCP servers (Part.Owner of KindMCPTools) carried in at least
// minSessions sessions, called in at least one session but at most maxCallShare
// of the sessions that carried them, and with median definition size at least
// minChars. Sorted by Chars descending, then Name ascending.
func RareMCP(sessions []Session, minSessions int, maxCallShare float64, minChars int) []MCPServerUsage {
	calledSessions := map[string]int{}
	totalCalls := map[string]int{}
	chars := map[string][]float64{}
	withTools := 0
	for _, s := range sessions {
		if len(s.Tools) == 0 {
			continue
		}
		withTools++
		sessionCalled := map[string]bool{}
		for n, c := range s.Calls {
			if rest, ok := strings.CutPrefix(n, "mcp__"); ok && c > 0 {
				server, _, _ := strings.Cut(rest, "__")
				sessionCalled[server] = true
				totalCalls[server] += c
			}
		}
		for srv := range sessionCalled {
			calledSessions[srv]++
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
	var out []MCPServerUsage
	for n, v := range chars {
		sessCount := len(v)
		med := int(math.Round(median(v)))
		cs := calledSessions[n]
		if sessCount >= minSessions && cs > 0 && float64(cs)/float64(sessCount) <= maxCallShare && med >= minChars {
			out = append(out, MCPServerUsage{
				Name:           n,
				Chars:          med,
				Sessions:       sessCount,
				CalledSessions: cs,
				Calls:          totalCalls[n],
			})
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
