// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package operatorexport

import (
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// TokenRatio is the bytes-per-token ratio the export's token figures used, the
// same block every other surface emits (tokencalib.View) in the export's
// closed shape: numbers, a bool and three bounded strings. AgeDays is 0 and
// Freshness "" when the age is unknown or the ratio is the fallback.
type TokenRatio struct {
	BytesPerToken float64 `json:"bytes_per_token"`
	Calibrated    bool    `json:"calibrated"`
	Steps         int     `json:"steps"`
	Sessions      int     `json:"sessions"`
	WindowDays    int     `json:"window_days"`
	Source        string  `json:"source"`
	MeasuredAt    string  `json:"measured_at"`
	AgeDays       int     `json:"age_days"`
	Freshness     string  `json:"freshness"`
}

// tokenRatioOf maps a calibration onto the export block.
func tokenRatioOf(c tokencalib.Calibration) TokenRatio {
	v := c.View()
	r := TokenRatio{BytesPerToken: v.BytesPerToken, Calibrated: v.Calibrated, Steps: v.Steps, Sessions: v.Sessions,
		WindowDays: v.WindowDays, Source: v.Source, MeasuredAt: v.MeasuredAt, Freshness: v.Freshness}
	if v.AgeDays != nil {
		r.AgeDays = *v.AgeDays
	}
	return r
}

// sourceValue allows "assumed" or a comma list of log-format codes
// (lowercase letters, digits and hyphens, e.g. "claude-jsonl"): a code, never
// a path or a name.
func sourceValue(v string) bool {
	if v == "" || len(v) > 64 {
		return false
	}
	for _, part := range strings.Split(v, ",") {
		if part == "" {
			return false
		}
		for _, r := range part {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

// measuredAtValue allows "" or an RFC3339 timestamp.
func measuredAtValue(v string) bool {
	if v == "" {
		return true
	}
	_, err := time.Parse(time.RFC3339, v)
	return err == nil
}

// freshnessValue allows "" (age unknown), "fresh" or "stale".
func freshnessValue(v string) bool {
	return v == "" || v == tokencalib.FreshnessFresh || v == tokencalib.FreshnessStale
}
