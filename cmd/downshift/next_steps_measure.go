// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/mainwork"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// followData is what the followed-steps measures read: the logs the report
// already loaded, and per harness its context-log sessions with the
// calibrated characters per token. Each step's metric uses the same inputs
// as the step itself, over a window [from, to).
type followData struct {
	events []telemetry.Event
	exec   []execwrap.Event
	skips  []execwrap.SkipEvent
	main   []mainwork.Record
	fixed  map[string]fixedSessionsRatio
	// unusedMCP is, per harness, the hashes of every unused MCP server.
	unusedMCP map[string][]uint32
	// rareMCP is, per harness, the hashes of every rarely-called MCP server.
	rareMCP map[string][]uint32
	// fixedFacts holds the tool and MCP facts (and Partial) of the
	// context-log evidence, for followFacts.
	fixedFacts accounting.NextStepsInput
}

type fixedSessionsRatio struct {
	sessions []fixedcontext.Session
	ratio    float64
}

// measure is the step's own metric for k over [from, to), and the ratio the
// context-size steps print tokens with (0 for the others).
func (d followData) measure(k accounting.StepKey, from, to time.Time) (accounting.StepMeasure, float64) {
	switch k.ID {
	case accounting.StepDenyUnusedTools, accounting.StepUnusedMCP, accounting.StepRareMCP:
		f := d.fixed[k.Harness]
		return fixedMeasure(f.sessions, k, from, to), f.ratio
	case accounting.StepShellChains:
		return chainMeasure(d.skips, d.exec, k.Harness, from, to), 0
	case accounting.StepUncutOutput:
		return uncutMeasure(d.exec, k.Harness, from, to), 0
	case accounting.StepRepeatedOutput:
		return repeatMeasure(d.exec, k.Harness, from, to), 0
	case accounting.StepMainWork:
		return mainWorkMeasure(d.main, k.Harness, from, to), 0
	case accounting.StepEffort:
		return effortMeasure(d.events, k.Harness, from, to), 0
	}
	return accounting.StepMeasure{}, 0
}

// between says whether an RFC 3339 time is in [from, to).
func between(ts string, from, to time.Time) bool {
	t, err := time.Parse(time.RFC3339Nano, ts)
	return err == nil && !t.Before(from) && t.Before(to)
}

// fixedMeasure: per main session that carried tools, the characters of the
// built-in tool definitions (deny-unused-tools) or of the step's MCP server
// (unused-mcp-server, matched by its hash). Resent every turn, so per session
// is per turn.
func fixedMeasure(sessions []fixedcontext.Session, k accounting.StepKey, from, to time.Time) accounting.StepMeasure {
	var m accounting.StepMeasure
	for _, s := range sessions {
		if s.Subagent || len(s.Tools) == 0 || s.Start.Before(from) || !s.Start.Before(to) {
			continue
		}
		m.Units++
		for _, p := range s.Parts {
			switch {
			case k.ID == accounting.StepDenyUnusedTools && p.Kind == fixedcontext.KindBuiltinTools,
				(k.ID == accounting.StepUnusedMCP || k.ID == accounting.StepRareMCP) && p.Kind == fixedcontext.KindMCPTools && accounting.SubjectHash(p.Owner) == k.Subject:
				m.Value += float64(p.Chars)
			}
		}
	}
	return m
}

// chainMeasure: the allowlisted commands left unwrapped inside a pipe, chain
// or redirect, over every allowlisted command the hook could wrap (those plus
// the ones it wrapped; a call the harness reviewed first names no family and is
// in neither).
func chainMeasure(skips []execwrap.SkipEvent, exec []execwrap.Event, harness string, from, to time.Time) accounting.StepMeasure {
	var m accounting.StepMeasure
	for _, s := range skips {
		if s.Harness == harness && s.Reason == execwrap.SkipMetachar && s.Family != "" && between(s.TS, from, to) {
			m.Value++
			m.Units++
		}
	}
	for _, e := range exec {
		if e.Harness == harness && e.Entry == execwrap.EntryHook && !e.NotARun() && between(e.TS, from, to) {
			m.Units++
		}
	}
	return m
}

// uncutMeasure: the bytes the model saw of runs left uncut, over the runs the
// harness delivered (uncutFacts' filter: no direct run).
func uncutMeasure(exec []execwrap.Event, harness string, from, to time.Time) accounting.StepMeasure {
	var m accounting.StepMeasure
	for _, e := range exec {
		if e.Harness != harness || e.Entry == execwrap.EntryDirect || e.NotARun() || !between(e.TS, from, to) {
			continue
		}
		m.Units++
		if uncutPassed(e) {
			m.Value += float64(uncutSeen(e))
		}
	}
	return m
}

// mainWorkMeasure: mechanical calls on a frontier model per main session (a
// distinct hashed session id); calls with no session id count no session.
func mainWorkMeasure(recs []mainwork.Record, harness string, from, to time.Time) accounting.StepMeasure {
	var in []mainwork.Record
	sessions := map[string]bool{}
	for _, r := range recs {
		if r.Harness == harness && between(r.TS, from, to) {
			in = append(in, r)
			if r.Session != "" {
				sessions[r.Session] = true
			}
		}
	}
	m := accounting.StepMeasure{Units: len(sessions)}
	if len(in) == 0 {
		return m
	}
	for _, row := range mainwork.Summarize(in, 0, to) {
		if row.Harness == harness {
			m.Value = float64(row.Frontier)
		}
	}
	return m
}

// effortMeasure: small-tier child runs at medium effort or higher, over the
// small-tier child runs (effortFacts over the window).
func effortMeasure(events []telemetry.Event, harness string, from, to time.Time) accounting.StepMeasure {
	var in []telemetry.Event
	for _, ev := range events {
		if ev.Harness == harness && between(ev.Timestamp, from, to) {
			in = append(in, ev)
		}
	}
	for _, f := range effortFacts(in, time.Time{}) {
		if f.Harness == harness {
			return accounting.StepMeasure{Value: float64(f.SmallHigh), Units: f.Small}
		}
	}
	return accounting.StepMeasure{}
}
