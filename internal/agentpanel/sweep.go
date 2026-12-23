// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"slices"
	"time"
)

// The mod's limits (agents/stale.ts, agents/roster.ts, tasks/stale.ts,
// tasks/board.ts, metrics/agent-row.ts); TestLimitsAreTheMods compares them.
const (
	StaleAfter     = 120 * time.Second
	GoneAfter      = 600 * time.Second
	TaskStaleAfter = 120 * time.Second
	MaxAgentRows   = 5
	MaxAgents      = 100
	MaxTasks       = 200
)

// Sweep is stale.ts: the harness's states in the mod's vocabulary, a running
// agent silent past StaleAfter marked stale and kept live until GoneAfter.
// An interrupted or closed turn with no answer is cancelled, never completed.
func Sweep(agents []Agent, now time.Time) []Agent {
	out := make([]Agent, 0, len(agents))
	for _, a := range agents {
		switch a.Status {
		case "interrupted", "closed":
			a.Status = Cancelled
		}
		if _, ok := looks[a.Status]; !ok {
			a.Status = Pending
		}
		touched := a.Touched
		if touched.IsZero() {
			touched = a.Started
		}
		if touched.IsZero() {
			touched = now
		}
		ended := !a.Ended.IsZero() && !a.Ended.After(now)
		if ended && (a.Status == Running || a.Status == Stale) {
			a.Status = Completed
		}
		if a.Status == Running && !ended && now.Sub(touched) > StaleAfter {
			a.Status = Stale
		}
		a.live = !ended && (a.Status == Running || (a.Status == Stale && now.Sub(touched) <= GoneAfter))
		out = append(out, a)
	}
	return bounded(out)
}

// bounded is roster.ts bounded: past MaxAgents the oldest ended agent goes
// first, and a running or stale one only when nothing has ended.
func bounded(agents []Agent) []Agent {
	for len(agents) > MaxAgents {
		drop := max(0, slices.IndexFunc(agents, func(a Agent) bool { return a.Status != Running && a.Status != Stale }))
		agents = slices.Delete(agents, drop, drop+1)
	}
	return agents
}

// SweepTasks is tasks/stale.ts sweepTasks on at most MaxTasks tasks: one in
// progress with no change for TaskStaleAfter is stale.
func SweepTasks(tasks []Task, now time.Time) []Task {
	out := slices.Clone(tasks[:min(len(tasks), MaxTasks)])
	for i, t := range out {
		if t.Status == Running && !t.Touched.IsZero() && now.Sub(t.Touched) > TaskStaleAfter {
			out[i].Status = Stale
		}
	}
	return out
}
