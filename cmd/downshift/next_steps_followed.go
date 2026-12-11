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
// metric over the window before, marks one followed when a later report finds
// its condition gone, and measures the same metric over an equal window after
// (accounting.UpdateStepRecords, accounting.JudgeFollowed). Report only.

// followedWindow is the before window and the equal after window.
const followedWindow = 7 * 24 * time.Hour

// followedMinDays: a report over a shorter window records nothing, since its
// facts can miss a step only because the window is short.
const followedMinDays = 7

// trackFollowedSteps updates the record file at path from this report (unless
// the window is short or a source was read only in part) and judges the
// followed steps.
func trackFollowedSteps(path string, in accounting.NextStepsInput, plan accounting.NextStepsPlan, d followData, days int, now time.Time) []accounting.FollowedStep {
	prev := accounting.LoadStepRecords(path)
	recs := prev
	if (days <= 0 || days >= followedMinDays) && !plan.Partial {
		recs = accounting.UpdateStepRecords(prev, shownSteps(in, plan, d, now), appliesKeys(in, d), now, followedWindow)
		if len(recs) > 0 || len(prev) > 0 {
			_ = accounting.SaveStepRecords(path, recs)
		}
	}
	return accounting.JudgeFollowed(recs, func(r accounting.StepRecord) (accounting.StepMeasure, float64) {
		from, to := r.AfterWindow(now)
		return d.measure(r.StepKey, from, to)
	}, now)
}

// shownSteps is the block's steps with their metric over the window ending now.
func shownSteps(in accounting.NextStepsInput, plan accounting.NextStepsPlan, d followData, now time.Time) []accounting.ShownStep {
	var out []accounting.ShownStep
	for _, s := range plan.Steps {
		k := accounting.StepKey{ID: s.ID, Harness: s.Harness}
		if s.ID == accounting.StepUnusedMCP {
			for _, f := range in.UnusedMCP {
				if f.Harness == s.Harness {
					k.Subject = accounting.SubjectHash(f.Server)
				}
			}
		}
		m, _ := d.measure(k, now.Add(-followedWindow), now)
		out = append(out, accounting.ShownStep{Key: k, Before: m})
	}
	return out
}

// appliesKeys is every step the facts still call for, uncapped; the MCP step
// applies to every unused server of its harness, not only the one it names.
func appliesKeys(in accounting.NextStepsInput, d followData) map[accounting.StepKey]bool {
	out := map[accounting.StepKey]bool{}
	for _, s := range accounting.ApplicableSteps(in) {
		k := accounting.StepKey{ID: s.ID, Harness: s.Harness}
		if s.ID != accounting.StepUnusedMCP {
			out[k] = true
			continue
		}
		for _, h := range d.unusedMCP[s.Harness] {
			k.Subject = h
			out[k] = true
		}
	}
	return out
}

// newFollowData gathers the measures' inputs: the report's logs, the
// main-work log, and per harness with a readable context log its sessions,
// ratio and unused MCP servers (as hashes).
func newFollowData(events []telemetry.Event, exec []execwrap.Event, skips []execwrap.SkipEvent, collect func(core.NamedCaps) fixedSessions) followData {
	d := followData{events: events, exec: exec, skips: skips, fixed: map[string]fixedSessionsRatio{}, unusedMCP: map[string][]uint32{}}
	if p, err := mainwork.Path(); err == nil {
		d.main, _ = mainwork.Read(p)
	}
	for _, h := range core.AllHarnessCaps() {
		if _, ok := fixedContextReaders[h.Caps.ContextLogFormat]; !ok {
			continue
		}
		read := collect(h)
		got, ok := judgedSessions(read)
		if !ok {
			got = read.sessions
		}
		d.fixed[h.Harness] = fixedSessionsRatio{sessions: read.sessions, ratio: mainCharsPerToken(got)}
		for _, s := range fixedcontext.UnusedMCP(got, unusedToolsMinSessions) {
			d.unusedMCP[h.Harness] = append(d.unusedMCP[h.Harness], accounting.SubjectHash(s.Name))
		}
	}
	return d
}
