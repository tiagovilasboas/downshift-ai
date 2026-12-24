// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"sort"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// uncutFamilyOther labels runs no family claimed.
const uncutFamilyOther = accounting.UncutFamilyOther

// uncutPassed says whether a run's output reached the model uncut by a failure
// to recognise or hold it: not compacted, an actual run, and neither a
// deliberately short output, nor a failed command kept whole, nor a result kept
// whole for an agent that could not read a cut back.
func uncutPassed(e execwrap.Event) bool {
	if e.Compacted || e.NotARun() {
		return false
	}
	switch e.Passthrough {
	case execwrap.PassthroughSmallOutput, execwrap.PassthroughNonZeroExit, execwrap.PassthroughNoRetrieve:
		return false
	}
	return true
}

// uncutFacts sums, per harness and command family, the bytes the model saw of
// runs left uncut (execwrap.Event.SeenBytes, the harness-default limit applied)
// in the window; a post-run row counts what the harness would have shown
// (BaselineBytes) when that is less. Families only, never a command line or a
// path. Harness-agnostic: every harness present in the events gets its own
// fact; direct runs (typed, outside any hook) get none even when they name a
// harness.
func uncutFacts(events []execwrap.Event, since time.Time) []accounting.UncutFact {
	type key struct{ harness, family string }
	sums := map[key]*accounting.UncutFamily{}
	progs := map[key]map[string]int64{}
	for _, e := range events {
		if e.Harness == "" || e.Harness == execwrap.HarnessUnknown || e.Entry == execwrap.EntryDirect || !uncutPassed(e) || !inWindow(e.TS, since) {
			continue
		}
		fam := string(e.Family)
		if fam == "" {
			fam = uncutFamilyOther
		}
		k := key{e.Harness, fam}
		if sums[k] == nil {
			sums[k] = &accounting.UncutFamily{Family: fam}
		}
		sums[k].Bytes += uncutSeen(e)
		sums[k].Runs++
		if fam == uncutFamilyOther {
			if progs[k] == nil {
				progs[k] = map[string]int64{}
			}
			progs[k][uncutProgram(e)] += uncutSeen(e)
		}
	}
	byHarness := map[string][]accounting.UncutFamily{}
	otherProgs := map[string][]accounting.UncutProgram{}
	for k, m := range progs {
		otherProgs[k.harness] = sortedPrograms(m)
	}
	for k, v := range sums {
		byHarness[k.harness] = append(byHarness[k.harness], *v)
	}
	var out []accounting.UncutFact
	for h, fams := range byHarness {
		sort.Slice(fams, func(i, j int) bool {
			if fams[i].Bytes != fams[j].Bytes {
				return fams[i].Bytes > fams[j].Bytes
			}
			return fams[i].Family < fams[j].Family
		})
		out = append(out, accounting.UncutFact{Harness: h, Families: fams, OtherPrograms: otherProgs[h]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Harness < out[j].Harness })
	return out
}

// uncutSeen is what the model saw of an uncut run: the report's SeenBytes, and
// for a post-run row (seen whole) no more than the harness would have shown of
// its own output anyway.
func uncutSeen(e execwrap.Event) int64 {
	if e.Entry == execwrap.EntryPostToolUse {
		return min(e.SeenBytes(), e.BaselineBytes())
	}
	return e.SeenBytes()
}

// uncutProgram is the program a no-compressor run is grouped under.
// Rows written before Program existed fall back to Prog (the producer code)
// and then Head (the command-head code); codes only, never text.
func uncutProgram(e execwrap.Event) string {
	for _, p := range []string{e.Program, e.Prog, e.Head} {
		if p != "" && p != "unknown" {
			return p
		}
	}
	return accounting.UncutUnknownProgram
}

// sortedPrograms orders programs by bytes, largest first, then by name.
func sortedPrograms(m map[string]int64) []accounting.UncutProgram {
	out := make([]accounting.UncutProgram, 0, len(m))
	for n, b := range m {
		out = append(out, accounting.UncutProgram{Name: n, Bytes: b})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Name < out[j].Name
	})
	return out
}
