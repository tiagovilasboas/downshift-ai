// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import "sort"

// AgentOutcome is the outcome matrix folded to one agent, across origin and
// tier: how many of its tasks ran on each tier and how they ended. The agent
// is a squad agent's name, a built-in type or "custom". Observational: agents
// get different work, so one row does not compare with another.
type AgentOutcome struct {
	Agent                string
	Small, Mid, Frontier int
	OriginOutcome
}

// OutcomesByAgent sums the matrix rows per agent, the agent with most tasks
// first and ties by name.
func OutcomesByAgent(rows []OutcomeMatrixRow) []AgentOutcome {
	by := map[string]*AgentOutcome{}
	for _, r := range rows {
		if r.N == 0 {
			continue
		}
		a := by[r.AgentType]
		if a == nil {
			a = &AgentOutcome{Agent: r.AgentType}
			by[r.AgentType] = a
		}
		a.N += r.N
		switch r.Tier {
		case RanSmall:
			a.Small += r.N
		case RanMid:
			a.Mid += r.N
		case RanFrontier:
			a.Frontier += r.N
		}
		c := &a.Outcomes
		c.Errored += r.Outcomes.Errored
		c.Reworked += r.Outcomes.Reworked
		c.CheckFailed += r.Outcomes.CheckFailed
		c.AcceptedChecked += r.Outcomes.AcceptedChecked
		c.AcceptedUnchecked += r.Outcomes.AcceptedUnchecked
		c.AcceptedNotMeasurable += r.Outcomes.AcceptedNotMeasurable
		c.Unknown += r.Outcomes.Unknown
	}
	out := make([]AgentOutcome, 0, len(by))
	for _, a := range by {
		out = append(out, *a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].N != out[j].N {
			return out[i].N > out[j].N
		}
		return out[i].Agent < out[j].Agent
	})
	return out
}
