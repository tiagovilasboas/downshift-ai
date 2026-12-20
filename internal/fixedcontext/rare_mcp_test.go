// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import "testing"

func TestRareMCP(t *testing.T) {
	many := func(n int, s Session) []Session {
		out := make([]Session, n)
		for i := range out {
			out[i] = s
		}
		return out
	}

	t.Run("rare expensive server included, unused and frequent and small excluded", func(t *testing.T) {
		baseParts := map[string]int{
			"rare-big": 6000,
			"unused":   6000,
			"frequent": 6000,
			"small":    2000,
		}
		var sessions []Session
		// 19 sessions with no calls
		sessions = append(sessions, many(19, mcpSession(baseParts, nil))...)
		// 1 session calling rare-big (multiple calls in same session = 1 called session) and small
		sessions = append(sessions, mcpSession(baseParts, map[string]int{
			"mcp__rare-big__search": 2,
			"mcp__rare-big__fetch":  3,
			"mcp__small__ping":      1,
		}))
		// 5 sessions calling frequent (5/25 = 20% > 5%)
		sessions = append(sessions, many(5, mcpSession(baseParts, map[string]int{"mcp__frequent__run": 1}))...)

		got := RareMCP(sessions, 10, 0.05, 4000)
		if len(got) != 1 {
			t.Fatalf("got %+v, want 1 rare server", got)
		}
		if got[0].Name != "rare-big" || got[0].Chars != 6000 || got[0].Sessions != 25 || got[0].CalledSessions != 1 || got[0].Calls != 5 {
			t.Errorf("got[0] = %+v", got[0])
		}
	})

	t.Run("too few total sessions or per-server sessions excluded", func(t *testing.T) {
		sessions := append(many(9, mcpSession(nil, nil)),
			mcpSession(map[string]int{"few": 8000}, map[string]int{"mcp__few__x": 1}))
		if got := RareMCP(sessions, 10, 0.05, 4000); len(got) != 0 {
			t.Errorf("per-server sessions < minSessions: got %+v, want nil", got)
		}
		if got := RareMCP(sessions[:5], 10, 0.05, 4000); len(got) != 0 {
			t.Errorf("total sessions < minSessions: got %+v, want nil", got)
		}
	})

	t.Run("sorted by Chars descending then Name ascending", func(t *testing.T) {
		parts := map[string]int{"b-mid": 5000, "a-mid": 5000, "top": 9000}
		sessions := append(many(19, mcpSession(parts, nil)),
			mcpSession(parts, map[string]int{"mcp__b-mid__x": 1, "mcp__a-mid__x": 1, "mcp__top__x": 1}))
		got := RareMCP(sessions, 20, 0.05, 4000)
		if len(got) != 3 || got[0].Name != "top" || got[1].Name != "a-mid" || got[2].Name != "b-mid" {
			t.Errorf("order = %+v, want top, a-mid, b-mid", got)
		}
	})
}
