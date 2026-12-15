// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tokencalib

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Profiles contains independent samples. The empty model is the harness
// fallback, used only when the command's model was not recorded.
type Profiles map[string]map[string]Calibration

var modelID = lazyre.New(`^[a-zA-Z0-9][a-zA-Z0-9._:+-]{0,127}$`)

func ModelID(s string) string {
	if modelID.MatchString(s) {
		return s
	}
	return ""
}

// Add partitions one harness's sample; the global median is diagnostic only.
func (p Profiles) Add(harness, source string, steps []Step, now time.Time) {
	byModel := map[string][]Step{}
	for _, s := range steps {
		if id := ModelID(s.Model); id != "" && s.Usable() {
			byModel[id] = append(byModel[id], s)
		}
	}
	rows := map[string]Calibration{"": Calibrate(steps, source, now)}
	for id, sample := range byModel {
		if len(sample) >= MinSteps {
			rows[id] = Calibrate(sample, source, now)
		}
	}
	p[harness] = rows
}

// For never borrows another known model's ratio, even within a harness.
// A nil index represents an explicitly supplied standalone ratio.
func (c Calibration) For(harness, model string) Calibration {
	if c.Profiles == nil {
		return c
	}
	r := (*c.Profiles)[harness][model]
	r.AsOf = c.AsOf
	return r
}
