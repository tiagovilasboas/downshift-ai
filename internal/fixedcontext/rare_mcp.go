// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import "math"

// MCPServerUsage is an MCP server whose tool definitions sessions carried in
// full (not deferred) and that was called only rarely.
type MCPServerUsage struct {
	Name           string
	Chars          int
	Sessions       int
	CalledSessions int
}

// RareMCP lists MCP servers (Part.Owner of KindMCPTools) carried in at least
// minSessions sessions, called in at least one session but at most maxCallShare
// of the sessions that carried them, and with median definition size at least
// minChars. Sorted by Chars descending, then Name ascending.
func RareMCP(sessions []Session, minSessions int, maxCallShare float64, minChars int) []MCPServerUsage {
	withTools, chars, calledSessions := collectMCPUsage(sessions)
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
			})
		}
	}
	sortMCPByChars(out, func(u MCPServerUsage) (int, string) { return u.Chars, u.Name })
	return out
}
