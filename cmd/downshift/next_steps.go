// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strconv"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/mainwork"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// Next steps: the few actions that would save this dev the most tokens, from
// data Downshift already collected here. This file gathers the facts; the
// ranking and the wording are accounting.RankNextSteps. Harness facts come
// from HarnessCapabilities only: a harness that cannot honor a step gets none.

// fillReportNextSteps sets the report's Next steps from what runReport already
// loaded, plus the context-log read the report already did for its tool-deny
// and own-context estimates (cache): the tool and MCP steps are report only,
// as `session` must stay fast.
func fillReportNextSteps(data *reportOut, events []telemetry.Event, execEvents []execwrap.Event, days int, home string, cache fixedSessionCache) {
	now := time.Now()
	since := windowStart(days, now)
	skips, _ := accounting.ReadSkipEvents()
	in := accounting.NextStepsInput{
		ShellChains: shellChainFacts(skips, since),
		MainWork:    mainWorkFacts(data.MainSessionWork),
		Effort:      effortFacts(events, since),
		Uncut:       uncutFacts(execEvents, since),
		Repeats:     repeatFacts(execEvents, since),
	}
	collect := func(h core.NamedCaps) fixedSessions { return cache.collect(h, home, days, now) }
	addFixedContextFacts(&in, home, collect)
	plan := accounting.RankNextSteps(in)
	data.NextSteps, data.NextStepsPartial = plan.Steps, plan.Partial
	data.NextStepsFacts = factsFreshness(collect)
	data.FollowedSteps = []accounting.FollowedStep{}
	if path, err := accounting.FollowedStepsPath(); err == nil {
		data.FollowedSteps = trackFollowedSteps(path, in, plan, newFollowData(events, execEvents, skips, home, collect, now), days, now)
	}
}

// sessionNextSteps is the session view's block: the steps that need neither a
// transcript read nor the whole event log, over the report's default window.
// The session view reads only the log's tail to stay fast, so the effort step
// (every child's usage record) is the report's.
func sessionNextSteps(now time.Time) accounting.NextStepsPlan {
	since := windowStart(defaultReportDays, now)
	skips, _ := accounting.ReadSkipEvents()
	return accounting.RankNextSteps(accounting.NextStepsInput{
		ShellChains: shellChainFacts(skips, since),
		MainWork:    mainWorkFacts(mainWorkRows(defaultReportDays, now)),
	})
}

// windowStart is the start of a days window; zero (everything) when days <= 0.
func windowStart(days int, now time.Time) time.Time {
	if days <= 0 {
		return time.Time{}
	}
	return now.AddDate(0, 0, -days)
}

func inWindow(ts string, since time.Time) bool {
	if since.IsZero() {
		return true
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	return err == nil && !t.Before(since)
}

// shellChainFacts counts, per harness that can rewrite a shell command, the
// metachar skips whose command named an allowlisted family: run alone, that
// command is wrapped.
func shellChainFacts(skips []execwrap.SkipEvent, since time.Time) []accounting.ShellChainFact {
	count := map[string]int{}
	for _, s := range skips {
		if s.Reason == execwrap.SkipMetachar && s.Family != "" && inWindow(s.TS, since) {
			count[s.Harness]++
		}
	}
	var out []accounting.ShellChainFact
	for _, h := range core.AllHarnessCaps() {
		if n := count[h.Harness]; n > 0 && h.Caps.CanRewriteShellCommand {
			out = append(out, accounting.ShellChainFact{Harness: h.Harness, Calls: n, PostRun: h.Caps.ReplacesOutputOf(core.CategoryShell)})
		}
	}
	return out
}

// mainWorkFacts keeps the harnesses that observe main-session tools and can
// route a subagent to a lighter model.
func mainWorkFacts(rows []mainwork.HarnessRow) []accounting.MainWorkFact {
	var out []accounting.MainWorkFact
	for _, r := range rows {
		if caps, ok := core.CapsFor(r.Harness); ok && r.Observed && r.Frontier > 0 && caps.CanRewriteModel {
			out = append(out, accounting.MainWorkFact{Harness: r.Harness, Frontier: r.Frontier})
		}
	}
	return out
}

// effortFacts reads the effort each child ran at from its usage record (the
// last one per agent), for harnesses whose spawns can carry an effort.
func effortFacts(events []telemetry.Event, since time.Time) []accounting.EffortFact {
	last := map[string]telemetry.Event{}
	var order []string
	for i, ev := range events {
		if ev.Outcome != telemetry.OutcomeUsage || !accounting.KnownEffort(ev.FinalEffort) || !inWindow(ev.Timestamp, since) {
			continue
		}
		key := ev.Harness + "/" + ev.AgentHash
		if ev.AgentHash == "" {
			key = ev.Harness + "/#" + strconv.Itoa(i) // no agent id: each record is its own child
		}
		if _, seen := last[key]; !seen {
			order = append(order, key)
		}
		last[key] = ev
	}
	facts := map[string]*accounting.EffortFact{}
	for _, k := range order {
		ev := last[k]
		f := facts[ev.Harness]
		if f == nil {
			f = &accounting.EffortFact{Harness: ev.Harness, ByLevel: map[string]int{}}
			facts[ev.Harness] = f
		}
		f.ByLevel[ev.FinalEffort]++
		if telemetry.DirectionCatalog == nil {
			continue
		}
		if _, tier, ok := telemetry.DirectionCatalog.Lookup(ev.Harness, ev.ToModel); ok {
			f.TierKnown++
			if tier == telemetry.TierRankSmall {
				f.Small++
				if accounting.EffortAtLeastMedium(ev.FinalEffort) {
					f.SmallHigh++
				}
			}
		}
	}
	var out []accounting.EffortFact
	for _, h := range core.AllHarnessCaps() {
		if f := facts[h.Harness]; f != nil && h.Caps.CanApplyEffort {
			out = append(out, *f)
		}
	}
	return out
}
