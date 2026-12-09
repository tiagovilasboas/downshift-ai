// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// DirectHarness is the ByHarness key of the direct runs. A direct run has no
// hook payload, so the harness on its row (inferred from the environment on
// rows written before that stopped) does not say a harness ran it.
const DirectHarness = "direct"

// ByHarness is Compute per harness over one scope. The retrieval log is
// applied once over the whole window before the split, so a read-back of an
// id kept in two harnesses is charged once. Telemetry events group by their
// harness; exec rows by theirs ("" is UnknownHarness), and every direct run
// under DirectHarness, whose Numbers carry it in Direct.
func ByHarness(events []telemetry.Event, execEvents []execwrap.Event, scope Scope) map[string]Numbers {
	return byHarnessAt(events, execEvents, nil, scope, time.Now())
}

func byHarnessAt(events []telemetry.Event, execEvents []execwrap.Event, retrievals []execwrap.Retrieval, scope Scope, now time.Time) map[string]Numbers {
	tel := map[string][]telemetry.Event{}
	for _, ev := range events {
		if ev.Harness != "" {
			tel[ev.Harness] = append(tel[ev.Harness], ev)
		}
	}
	exe := map[string][]execwrap.Event{}
	scoped := applyWindowedRetrievals(scopeExec(execEvents, scope, now), retrievals, scope, now)
	for _, ev := range scoped {
		h := execHarness(ev)
		exe[h] = append(exe[h], ev)
	}
	out := map[string]Numbers{}
	for h, evs := range tel {
		out[h] = computeApplied(evs, exe[h], scope)
	}
	for h, evs := range exe {
		if _, done := out[h]; !done {
			out[h] = computeApplied(nil, evs, scope)
		}
	}
	return out
}

// execHarness is the per-harness key of an exec row: DirectHarness for a
// direct run, UnknownHarness for a row with no harness, else its harness.
func execHarness(ev execwrap.Event) string {
	switch {
	case isDirectExec(ev):
		return DirectHarness
	case ev.Harness == "":
		return UnknownHarness
	}
	return ev.Harness
}
