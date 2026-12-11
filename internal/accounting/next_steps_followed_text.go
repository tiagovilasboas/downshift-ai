// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"math"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

// The block's title and caption in `report` (text and markdown).
const (
	FollowedTitle   = "Steps you followed"
	FollowedCaption = "a step the report showed that stopped applying over a full 7-day window with enough activity: its own metric per session, run or command, over the window just before it stopped applying and an equal window after; a before/after comparison, with no control for other changes"
)

// FollowedStepLine is one numbered line of the block: the step, when it was
// shown and stopped applying, and before → after per unit, too little data,
// or not attributable. Numbers and step names only.
func FollowedStepLine(i int, f FollowedStep) string {
	head := fmt.Sprintf("%d. %s: %s (shown %s, stopped applying %s)", i+1, f.Harness, f.Step, f.Shown, f.Followed)
	switch f.Status {
	case FollowedNotAttributable:
		return fmt.Sprintf("%s: not attributable, the %s step stopped applying in the same period.", head, f.ChangedWith)
	case FollowedTooLittle:
		return fmt.Sprintf("%s: too little data (%d %s before, %d after; needs %d each).", head, f.BeforeUnits, f.Per, f.AfterUnits, f.MinUnits)
	}
	basis := BasisMeasured
	if f.Kind == KindTokens {
		basis = BasisEstimated // characters measured, tokens through the calibrated ratio
	}
	line := fmt.Sprintf("%s: %s → %s %s, %s, over %d %s before and %d after (%s days before, %s after)",
		head, followedFigure(f, f.Before), followedFigure(f, f.After), f.Unit, basis,
		f.BeforeUnits, f.Per, f.AfterUnits, trimDays(f.WindowDays), trimDays(f.AfterDays))
	if f.After >= f.Before {
		line += "; no drop"
	}
	return line + "; kind " + f.Kind + "."
}

// followedFigure prints a per-unit figure in the step's unit.
func followedFigure(f FollowedStep, v float64) string {
	switch {
	case f.Kind == KindTokens:
		return "≈" + readout.ShortTokens(int64(math.Round(v)))
	case followedSpec(f.ID, 0).format == formatBytes:
		return FormatBytes(int64(math.Round(v)))
	}
	return fmt.Sprintf("%.1f", v)
}

func trimDays(d float64) string {
	if d == math.Trunc(d) {
		return fmt.Sprintf("%.0f", d)
	}
	return fmt.Sprintf("%.1f", d)
}
