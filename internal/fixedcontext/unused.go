// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fixedcontext

import (
	"math"
	"sort"
)

// Candidate is a built-in tool the harness loads but no session ever called.
type Candidate struct {
	Name     string
	Chars    int // median definition length over the sessions that loaded it
	Sessions int // sessions that loaded it
}

// Unused lists the tools that are loaded in full (not deferred, not MCP, not
// protected) and called in none of the sessions given. Pass main and subagent
// sessions together: a deny applies to subagents too. Fewer than minSessions
// sessions with a tool list is too little evidence, so nothing is listed
// (doubt keeps the tool). Sorted by Chars, largest first.
func Unused(sessions []Session, protected []string, minSessions int) []Candidate {
	skip := map[string]bool{}
	for _, p := range protected {
		skip[p] = true
	}
	called := map[string]bool{}
	chars := map[string][]float64{}
	withTools := 0
	for _, s := range sessions {
		if len(s.Tools) == 0 {
			continue
		}
		withTools++
		for n, c := range s.Calls {
			if c > 0 {
				called[n] = true
			}
		}
		seen := map[string]bool{}
		for _, t := range s.Tools {
			if t.Deferred || t.MCP || skip[t.Name] || seen[t.Name] {
				continue
			}
			seen[t.Name] = true
			chars[t.Name] = append(chars[t.Name], float64(t.Chars))
		}
	}
	if withTools < minSessions || withTools == 0 {
		return nil
	}
	var out []Candidate
	for n, v := range chars {
		if !called[n] {
			out = append(out, Candidate{Name: n, Chars: int(math.Round(median(v))), Sessions: len(v)})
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
