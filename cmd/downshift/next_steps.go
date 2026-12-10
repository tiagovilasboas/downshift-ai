// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"math"
	"strconv"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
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
func fillReportNextSteps(data *reportOut, events []telemetry.Event, days int, home string, cache fixedSessionCache) {
	now := time.Now()
	since := windowStart(days, now)
	skips, _ := accounting.ReadSkipEvents()
	in := accounting.NextStepsInput{
		ShellChains: shellChainFacts(skips, since),
		MainWork:    mainWorkFacts(data.MainSessionWork),
		Effort:      effortFacts(events, since),
	}
	addFixedContextFacts(&in, home, func(h core.NamedCaps) fixedSessions { return cache.collect(h, home, days, now) })
	plan := accounting.RankNextSteps(in)
	data.NextSteps, data.NextStepsPartial = plan.Steps, plan.Partial
}

// sessionNextSteps is the session view's block: the steps that need no
// transcript read, over the report's default window. The tree read only the
// log's tail, so the effort step reads the whole event log (the main-work
// summary reads it too); tail is the fallback when that read fails.
func sessionNextSteps(tail []telemetry.Event, now time.Time) accounting.NextStepsPlan {
	since := windowStart(defaultReportDays, now)
	events, err := telemetry.ReadEvents()
	if err != nil {
		events = tail
	}
	skips, _ := accounting.ReadSkipEvents()
	return accounting.RankNextSteps(accounting.NextStepsInput{
		ShellChains: shellChainFacts(skips, since),
		MainWork:    mainWorkFacts(mainWorkRows(defaultReportDays, now)),
		Effort:      effortFacts(events, since),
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

// addFixedContextFacts judges, per harness with a readable context log, from
// the report's one read of that log (main and subagent sessions, newest
// first). It keeps the newest unusedToolsLimit sessions, the evidence doctor's
// unused-tools row judges from; a read the time budget cut before that many
// judges nothing and marks the list partial.
func addFixedContextFacts(in *accounting.NextStepsInput, home string, collect func(core.NamedCaps) fixedSessions) {
	for _, h := range core.AllHarnessCaps() {
		if _, ok := fixedContextReaders[h.Caps.ContextLogFormat]; !ok {
			continue
		}
		read := collect(h)
		got := read.sessions
		if read.truncated && len(got) < unusedToolsLimit {
			in.Partial = true
			continue
		}
		if len(got) > unusedToolsLimit {
			got = got[:unusedToolsLimit]
		}
		var main []fixedcontext.Session
		sessions := 0
		for _, s := range got {
			if len(s.Tools) > 0 {
				sessions++
			}
			if !s.Subagent {
				main = append(main, s)
			}
		}
		ratio := fixedcontext.Summarize(main).CharsPerToken
		if h.Caps.ToolDenyKey != "" {
			cands := notYetDenied(fixedcontext.Unused(got, h.Caps.ToolDenyProtected, unusedToolsMinSessions), h.Caps, home)
			if len(cands) > 0 {
				chars := 0
				for _, c := range cands {
					chars += c.Chars
				}
				in.UnusedTools = append(in.UnusedTools, accounting.UnusedToolsFact{
					Harness: h.Harness, Tools: len(cands), Sessions: sessions, Chars: chars, Tokens: perTurnTokens(chars, ratio)})
			}
		}
		if servers := fixedcontext.UnusedMCP(got, unusedToolsMinSessions); len(servers) > 0 {
			s := servers[0]
			in.UnusedMCP = append(in.UnusedMCP, accounting.UnusedMCPFact{
				Harness: h.Harness, Server: s.Name, Sessions: s.Sessions, Chars: s.Chars, Tokens: perTurnTokens(s.Chars, ratio)})
		}
	}
}

// perTurnTokens converts characters with the calibrated ratio; 0 when none.
func perTurnTokens(chars int, ratio float64) int64 {
	if ratio <= 0 {
		return 0
	}
	return int64(math.Round(float64(chars) / ratio))
}
