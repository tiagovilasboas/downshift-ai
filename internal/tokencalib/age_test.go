// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tokencalib

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// The ratio carries its age and sample on every label and JSON view, and is
// labelled stale past StaleAfter; it is still the ratio in use.
func TestCalibrationAgeAndStale(t *testing.T) {
	at := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	base := Calibration{BytesPerToken: 2.3, Steps: 599, Sessions: 40, WindowDays: WindowDays, Source: "claude-jsonl", At: at}
	cases := []struct {
		name, label, fresh string
		asOf               time.Time
		age                int
	}{
		{"same day", "calibrated: 2.3 bytes/token on 599 of your steps, measured today", FreshnessFresh, at.Add(time.Hour), 0},
		{"one day", "calibrated: 2.3 bytes/token on 599 of your steps, measured 1 day ago", FreshnessFresh, at.Add(25 * time.Hour), 1},
		{"at the window", "calibrated: 2.3 bytes/token on 599 of your steps, measured 30 days ago", FreshnessFresh, at.Add(StaleAfter), 30},
		{"past the window", "calibrated: 2.3 bytes/token on 599 of your steps, stale: measured 45 days ago", FreshnessStale, at.Add(45 * 24 * time.Hour), 45},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cal := base
			cal.AsOf = c.asOf
			if got := cal.Label(); got != c.label {
				t.Errorf("Label = %q, want %q", got, c.label)
			}
			v := cal.View()
			if v.AgeDays == nil || *v.AgeDays != c.age || v.Freshness != c.fresh || v.MeasuredAt != "2026-11-01T12:00:00Z" ||
				v.Sessions != 40 || v.WindowDays != WindowDays || v.Steps != 599 {
				t.Errorf("View = %+v", v)
			}
			if cal.Ratio() != 2.3 {
				t.Errorf("a stale ratio is still used: Ratio = %v", cal.Ratio())
			}
		})
	}
}

// With no clock or no measurement time the label and view carry no age, and
// the fallback never claims one.
func TestCalibrationAgeUnknown(t *testing.T) {
	c := Calibration{BytesPerToken: 2.3, Steps: 599}
	if got := c.Label(); strings.Contains(got, "measured") {
		t.Errorf("no clock: %q", got)
	}
	c.AsOf = time.Now()
	if v := c.View(); v.AgeDays != nil || v.Freshness != "" || v.MeasuredAt != "" {
		t.Errorf("no measurement time: %+v", v)
	}
	fb := Calibration{At: time.Now().Add(-90 * 24 * time.Hour), AsOf: time.Now()}
	b, _ := json.Marshal(fb.View())
	if string(b) != `{"bytes_per_token":4,"calibrated":false,"source":"assumed"}` {
		t.Errorf("fallback view = %s", b)
	}
	if strings.Contains(fb.Label(), "measured") {
		t.Errorf("fallback label claims a measurement: %q", fb.Label())
	}
}

// AsOf is never stored: the cache holds the measurement only.
func TestCalibrationAsOfNotStored(t *testing.T) {
	b, _ := json.Marshal(Calibration{BytesPerToken: 2, Steps: 40, Sessions: 3, WindowDays: 30, At: time.Unix(0, 0).UTC(), AsOf: time.Now()})
	if strings.Contains(string(b), "as_of") || strings.Contains(string(b), "AsOf") || !strings.Contains(string(b), `"sessions":3`) {
		t.Errorf("stored = %s", b)
	}
}
