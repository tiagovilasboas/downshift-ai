// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

// weeklyUsed is each harness's last reported weekly used percentage. A reading
// of a week that is over is left out. nil with no data.
func weeklyUsed(now time.Time) map[string]float64 {
	var out map[string]float64
	for _, h := range core.AllHarnessCaps() {
		s, _ := quota.Load(h.Harness)
		if s == nil || s.Validate() != nil {
			continue
		}
		id := h.Caps.WeeklyQuotaWindow
		if id == "" {
			id = "seven_day"
		}
		for _, w := range s.Windows {
			over := !w.ResetsAt.IsZero() && !w.ResetsAt.After(now) ||
				w.ResetsAt.IsZero() && now.Sub(s.ObservedAt) > 7*24*time.Hour
			if w.ID != id || w.UsedPercent == nil || over {
				continue
			}
			if out == nil {
				out = map[string]float64{}
			}
			out[h.Harness] = *w.UsedPercent
		}
	}
	return out
}
