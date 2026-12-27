// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/mainwork"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// Steps you followed: the report records the steps it shows with their own
// metric over the fixed window, refreshes it while they still apply, marks one
// followed when its condition is gone over that window with enough activity,
// and measures the same metric over an equal window after
// (accounting.UpdateStepRecords, accounting.JudgeFollowed). Whether a step
// applies is judged on facts of the fixed window (followFacts), never on the
// report's --days. Report only.

// followedWindow is the fixed window: the before, the equal after, and the
// window whether a step still applies is judged on.
const followedWindow = 7 * 24 * time.Hour

// followedMinDays: a report over a shorter window records nothing, since the
// logs it loaded may not cover the fixed window.
const followedMinDays = 7

// trackFollowedSteps updates the record file at path from this report (unless
// the window is short or a source was read only in part) and judges the
// followed steps. in is the report's input (the shown steps' MCP server);
// whether a step applies comes from followFacts.
func trackFollowedSteps(path string, in accounting.NextStepsInput, plan accounting.NextStepsPlan, d followData, days int, now time.Time) []accounting.FollowedStep {
	prev := accounting.LoadStepRecords(path)
	recs := prev
	fin := followFacts(d, now)
	if (days <= 0 || days >= followedMinDays) && !plan.Partial && !fin.Partial {
		cur := accounting.StepsNow{
			Shown:   shownKeys(in, plan),
			Applies: appliesKeys(fin, d),
			Latest: func(k accounting.StepKey) accounting.StepMeasure {
				m, _ := d.measure(k, now.Add(-followedWindow), now)
				return m
			},
		}
		recs = accounting.UpdateStepRecords(prev, cur, now, followedWindow)
		if len(recs) > 0 || len(prev) > 0 {
			_ = accounting.SaveStepRecords(path, recs)
		}
	}
	return accounting.JudgeFollowed(recs, func(r accounting.StepRecord) (accounting.StepMeasure, float64) {
		from, to := r.AfterWindow(now)
		return d.measure(r.StepKey, from, to)
	}, now)
}

// followFacts is the facts over the fixed window ending now, whatever the
// report's --days: the logs' steps over followedWindow, the tool and MCP steps
// from the context-log evidence newFollowData judged (newest sessions of the
// last fixedContextDays, the doctor's rule).
func followFacts(d followData, now time.Time) accounting.NextStepsInput {
	since := now.Add(-followedWindow)
	return accounting.NextStepsInput{
		UnusedTools: d.fixedFacts.UnusedTools,
		UnusedMCP:   d.fixedFacts.UnusedMCP,
		RareMCP:     d.fixedFacts.RareMCP,
		ShellChains: shellChainFacts(d.skips, since),
		MainWork:    mainWorkFacts(mainwork.Summarize(d.main, int(followedWindow/(24*time.Hour)), now)),
		Effort:      effortFacts(d.events, since),
		Uncut:       uncutFacts(d.exec, since),
		Repeats:     repeatFacts(d.exec, since),
		Partial:     d.fixedFacts.Partial,
	}
}

// shownKeys is the block's steps as record keys.
func shownKeys(in accounting.NextStepsInput, plan accounting.NextStepsPlan) []accounting.StepKey {
	var out []accounting.StepKey
	for _, s := range plan.Steps {
		k := accounting.StepKey{ID: s.ID, Harness: s.Harness}
		switch s.ID {
		case accounting.StepUnusedMCP:
			for _, f := range in.UnusedMCP {
				if f.Harness == s.Harness {
					k.Subject = accounting.SubjectHash(f.Server)
				}
			}
		case accounting.StepRareMCP:
			for _, f := range in.RareMCP {
				if f.Harness == s.Harness {
					k.Subject = accounting.SubjectHash(f.Server)
				}
			}
		}
		out = append(out, k)
	}
	return out
}

// appliesKeys is every step the facts still call for, uncapped; the MCP steps
// apply to every unused or rare server of their harness, not only the one named.
func appliesKeys(in accounting.NextStepsInput, d followData) map[accounting.StepKey]bool {
	out := map[accounting.StepKey]bool{}
	for _, s := range accounting.ApplicableSteps(in) {
		k := accounting.StepKey{ID: s.ID, Harness: s.Harness}
		switch s.ID {
		case accounting.StepUnusedMCP:
			for _, h := range d.unusedMCP[s.Harness] {
				k.Subject = h
				out[k] = true
			}
		case accounting.StepRareMCP:
			for _, h := range d.rareMCP[s.Harness] {
				k.Subject = h
				out[k] = true
			}
		default:
			out[k] = true
		}
	}
	return out
}

// newFollowData gathers the measures' inputs: the report's logs, the
// main-work log, and per harness with a readable context log its sessions,
// ratio and unused MCP servers (as hashes), plus the tool and MCP facts. The
// context-log evidence keeps the sessions of the last fixedContextDays only,
// so a longer --days (which reads further back) does not change it.
func newFollowData(events []telemetry.Event, exec []execwrap.Event, skips []execwrap.SkipEvent, home string, collect func(core.NamedCaps) fixedSessions, now time.Time) followData {
	d := followData{events: events, exec: exec, skips: skips, fixed: map[string]fixedSessionsRatio{}, unusedMCP: map[string][]uint32{}, rareMCP: map[string][]uint32{}}
	if p, err := mainwork.Path(); err == nil {
		d.main, _ = mainwork.Read(p)
	}
	recent := func(h core.NamedCaps) fixedSessions {
		read := collect(h)
		read.sessions = sessionsSince(read.sessions, now.AddDate(0, 0, -fixedContextDays))
		return read
	}
	addFixedContextFacts(&d.fixedFacts, home, recent)
	for _, h := range core.AllHarnessCaps() {
		if _, ok := fixedContextReaders[h.Caps.ContextLogFormat]; !ok {
			continue
		}
		all := collect(h)
		got, ok := judgedSessions(recent(h))
		if !ok {
			got = all.sessions
		}
		d.fixed[h.Harness] = fixedSessionsRatio{sessions: all.sessions, ratio: mainCharsPerToken(got)}
		for _, s := range fixedcontext.UnusedMCP(got, unusedToolsMinSessions) {
			d.unusedMCP[h.Harness] = append(d.unusedMCP[h.Harness], accounting.SubjectHash(s.Name))
		}
		for _, s := range fixedcontext.RareMCP(got, unusedToolsMinSessions, rareMCPMaxCallShare, rareMCPMinChars) {
			d.rareMCP[h.Harness] = append(d.rareMCP[h.Harness], accounting.SubjectHash(s.Name))
		}
	}
	return d
}

// sessionsSince keeps the sessions that started at or after since, in order.
func sessionsSince(in []fixedcontext.Session, since time.Time) []fixedcontext.Session {
	var out []fixedcontext.Session
	for _, s := range in {
		if !s.Start.Before(since) {
			out = append(out, s)
		}
	}
	return out
}
