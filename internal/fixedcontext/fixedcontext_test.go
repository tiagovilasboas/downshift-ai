// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import (
	"math"
	"testing"
)

func logged(system, builtin, other int, first, prefix, input int64) Session {
	parts := []Part{
		Part{Kind: KindSystem, Chars: system},
		Part{Kind: KindBuiltinTools, Chars: builtin},
	}
	return Session{Logged: true, Fresh: true, Parts: parts, OtherChars: other, FirstTurnInput: first, PrefixChars: prefix, InputSide: input, Turns: 10}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

type sumCase struct {
	name       string
	in         []Session
	sessions   int
	logged     int
	ratio      float64
	perTurn    int64
	share      float64
	kind       Kind
	kindTokens int64
}

func sumCases() []sumCase {
	// ratios 2.0, 2.15 and 4.0 from first-turn usage 3000, 3000 and 1000.
	three := []Session{logged(4000, 2000, 0, 3000, 0, 1), logged(2150, 4300, 0, 3000, 0, 1), logged(2000, 2000, 0, 1000, 0, 1)}
	mcpPart := Part{Kind: KindMCPTools, Owner: "srv", Chars: 2150}
	mcp := Session{Logged: true, Fresh: true, Parts: []Part{mcpPart}, FirstTurnInput: 1000, InputSide: 1000}
	unlogged := Session{Turns: 3, InputSide: 9000, FirstTurnInput: 100}
	one := logged(2150, 4300, 0, 3000, 64500, 60000)
	return []sumCase{
		sumCase{name: "empty"},
		sumCase{name: "one logged", in: []Session{one}, sessions: 1, logged: 1, ratio: 2.15, perTurn: 3000, share: 0.5},
		sumCase{name: "median ratio", in: three, sessions: 3, logged: 3, ratio: 2.15, perTurn: 2791},
		sumCase{name: "unlogged moves no median", in: []Session{unlogged, one}, sessions: 2, logged: 1, ratio: 2.15, perTurn: 3000, share: 0.5},
		sumCase{name: "by kind", in: []Session{mcp}, sessions: 1, logged: 1, ratio: 2.15, perTurn: 1000, kind: KindMCPTools, kindTokens: 1000},
		sumCase{name: "other chars calibrate", in: []Session{logged(1000, 1000, 2150, 2000, 0, 1)}, sessions: 1, logged: 1, ratio: 2.075, perTurn: 964},
	}
}

func TestSummarize(t *testing.T) {
	for _, tc := range sumCases() {
		t.Run(tc.name, func(t *testing.T) {
			got := Summarize(tc.in)
			if got.Sessions != tc.sessions || got.Logged != tc.logged || !near(got.CharsPerToken, tc.ratio) ||
				got.PerTurnTokens != tc.perTurn || !near(got.ShareOfInput, tc.share) {
				t.Fatalf("got %+v", got)
			}
			if tc.kind != "" && got.ByKind[tc.kind] != tc.kindTokens {
				t.Fatalf("ByKind[%s] = %d, want %d", tc.kind, got.ByKind[tc.kind], tc.kindTokens)
			}
		})
	}
}
