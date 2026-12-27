// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import "fmt"

// How often one session must get the same stored output back before it counts.
// A failure counts one run sooner: from the third identical failure the exec
// layer stops cutting, so later runs may store nothing to match.
const (
	RepeatMinRuns       = 3
	RepeatMinFailedRuns = 2
)

// minRepeats is the fewest extra copies a harness needs before the step is
// shown when no failure repeated: one or two re-reads are ordinary work.
const minRepeats = 5

// RepeatFact is a harness's output that came back byte for byte inside one
// session: the extra copies after the first, and what the model saw of them.
// Only outputs whose original was stored can be matched, so it is a floor.
type RepeatFact struct {
	Harness  string
	Outputs  int   // distinct outputs that came back
	Repeats  int   // copies after the first, failures included
	Bytes    int64 // what the model saw of those copies
	Failures int   // of Outputs, the ones a failing run printed
}

// repeatStep points at the repetition; it never stops the agent. The bytes are
// measured, but a repeat can be needed (a context that was compacted, another
// subagent), so no saving is promised.
func repeatStep(f RepeatFact) (NextStep, bool) {
	if f.Failures == 0 && f.Repeats < minRepeats {
		return NextStep{}, false
	}
	title := fmt.Sprintf("%s: %s came back unchanged %s in the same session", f.Harness, stepPlural(f.Outputs, "output"), stepPlural(f.Repeats, "more time"))
	if f.Failures > 0 {
		title += fmt.Sprintf(", %d of them from failing commands; change the approach before running those again", f.Failures)
	} else {
		title += "; ask the agent to reuse the earlier result, or `downshift retrieve` the part it needs"
	}
	return NextStep{
		ID: StepRepeatedOutput, Harness: f.Harness, Title: title,
		Gain: fmt.Sprintf("%s of repeated output seen by the model, %s; not a promised saving", FormatBytes(f.Bytes), BasisMeasured),
		Unit: "bytes", Basis: BasisMeasured, Kind: KindUnmeasured,
	}, true
}
