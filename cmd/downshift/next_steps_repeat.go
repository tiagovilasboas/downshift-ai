// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// repeatGap is how soon after the previous copy an equal output must come back
// to count: the read dedup's lifetime. A later copy may be needed again, after
// a context the harness compacted or a new piece of work.
const repeatGap = time.Hour

// repeatable says whether a row can be matched with another copy of its
// output: a real run, delivered by a named harness, with a session and a
// stored original. The id is a hash of the stored text, so equal ids mean
// equal output; the command itself is never known here. MCP tools are left out:
// many answer every call with the same short receipt, which is no repetition.
func repeatable(e execwrap.Event) bool {
	return e.Kept != "" && e.Session != "" && e.Harness != "" && e.Harness != execwrap.HarnessUnknown &&
		e.Entry != execwrap.EntryDirect && e.Family != execwrap.FamilyMCPTool && !e.NotARun()
}

// repeatFacts counts, per harness, the outputs one session got again unchanged
// in the window, each copy within repeatGap of the one before. Harness-agnostic:
// it reads only the shared exec log.
func repeatFacts(events []execwrap.Event, since time.Time) []accounting.RepeatFact {
	type key struct {
		harness, session, kept string
		failed                 bool
	}
	type group struct {
		runs  int
		extra int64
		last  time.Time
	}
	groups := map[key]*group{}
	facts := map[string]*accounting.RepeatFact{}
	closeGroup := func(k key, g *group) {
		least := accounting.RepeatMinRuns
		if k.failed {
			least = accounting.RepeatMinFailedRuns
		}
		if g.runs < least {
			return
		}
		f := facts[k.harness]
		if f == nil {
			f = &accounting.RepeatFact{Harness: k.harness}
			facts[k.harness] = f
		}
		f.Outputs++
		f.Repeats += g.runs - 1
		f.Bytes += g.extra
		if k.failed {
			f.Failures++
		}
	}
	for _, e := range events {
		if !repeatable(e) || !inWindow(e.TS, since) {
			continue
		}
		at, err := time.Parse(time.RFC3339Nano, e.TS)
		if err != nil {
			continue
		}
		k := key{e.Harness, e.Session, e.Kept, e.ExitClass != execwrap.ExitClassZero}
		g := groups[k]
		if g != nil && at.Sub(g.last) <= repeatGap {
			g.runs, g.last = g.runs+1, at
			g.extra += e.SeenBytes()
			continue
		}
		if g != nil {
			closeGroup(k, g)
		}
		groups[k] = &group{runs: 1, last: at}
	}
	for k, g := range groups {
		closeGroup(k, g)
	}
	out := make([]accounting.RepeatFact, 0, len(facts))
	for _, f := range facts {
		out = append(out, *f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Harness < out[j].Harness })
	return out
}

// repeatMeasure: the bytes of repeated output the model saw, over the runs that
// could be matched (repeatFacts' filter).
func repeatMeasure(exec []execwrap.Event, harness string, from, to time.Time) accounting.StepMeasure {
	var in []execwrap.Event
	for _, e := range exec {
		if e.Harness == harness && repeatable(e) && between(e.TS, from, to) {
			in = append(in, e)
		}
	}
	m := accounting.StepMeasure{Units: len(in)}
	for _, f := range repeatFacts(in, time.Time{}) {
		m.Value += float64(f.Bytes)
	}
	return m
}
