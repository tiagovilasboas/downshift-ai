// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"strings"
)

// minUncutBytes is the least a harness must have passed uncut (what the model
// saw) before the step is shown: below it the list is noise.
const minUncutBytes = 1 << 20

// uncutShown is how many families the step names.
const uncutShown = 3

// UncutCandidatesCommand lists the shapes the compressors did not recognise.
const UncutCandidatesCommand = "downshift learning suggestions"

// UncutFamily is one command family's output that reached the model uncut:
// the bytes it saw (baseline-aware) and the runs. Never a command or a path.
type UncutFamily struct {
	Family string
	Bytes  int64
	Runs   int
}

// UncutFact is a harness's uncut output, families largest first.
type UncutFact struct {
	Harness  string
	Families []UncutFamily
}

// uncutStep names the families whose output Downshift did not cut. The figure
// is the size of what passed, not a promised saving, so the step is unmeasured.
func uncutStep(f UncutFact) (NextStep, bool) {
	var total int64
	for _, fam := range f.Families {
		total += fam.Bytes
	}
	if total < minUncutBytes {
		return NextStep{}, false
	}
	n := min(len(f.Families), uncutShown)
	parts := make([]string, n)
	for i, fam := range f.Families[:n] {
		parts[i] = fmt.Sprintf("%s (%s, %s)", fam.Family, FormatBytes(fam.Bytes), stepPlural(fam.Runs, "run"))
	}
	return NextStep{
		ID: StepUncutOutput, Harness: f.Harness,
		Title:   fmt.Sprintf("%s: %s passed %s uncut: %s", f.Harness, familiesText(len(f.Families)), FormatBytes(total), strings.Join(parts, ", ")),
		Command: UncutCandidatesCommand,
		Gain:    fmt.Sprintf("%s seen by the model, %s; the size of what passed, not a promised saving", FormatBytes(total), BasisMeasured),
		Unit:    "bytes", Basis: BasisMeasured, Kind: KindUnmeasured,
	}, true
}

func familiesText(n int) string {
	if n == 1 {
		return "1 command family"
	}
	return fmt.Sprintf("%d command families", n)
}
