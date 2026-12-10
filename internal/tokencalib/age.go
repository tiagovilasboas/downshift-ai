// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tokencalib

import (
	"fmt"
	"time"
)

// WindowDays is how many days of session logs one measurement reads.
const WindowDays = 30

// StaleAfter is the age past which a calibrated ratio is shown as stale. It is
// the measurement window: past it, not one step of the sample falls in the
// days a new measurement would read, so the ratio describes another period of
// the user's work (models, tokenizers and the mix of output change). A stale
// ratio is still used, since it was measured on this user's sessions and the
// fallback was not, but every label says it is stale. MaxAge (7 days) stays
// the age at which doctor measures again.
const StaleAfter = WindowDays * 24 * time.Hour

// Values of View.Freshness.
const (
	FreshnessFresh = "fresh"
	FreshnessStale = "stale"
)

// AgeDays is how many whole days before AsOf the ratio was measured; false
// when either time is unknown.
func (c Calibration) AgeDays() (int, bool) {
	if c.At.IsZero() || c.AsOf.IsZero() {
		return 0, false
	}
	return max(0, int(c.AsOf.Sub(c.At)/(24*time.Hour))), true
}

// StaleRatio reports a calibrated ratio measured more than StaleAfter before
// AsOf. False when the age is unknown.
func (c Calibration) StaleRatio() bool {
	_, ok := c.AgeDays()
	return ok && c.AsOf.Sub(c.At) > StaleAfter
}

// agePhrase is ", measured 2 days ago" or ", stale: measured 45 days ago";
// "" when the age is unknown.
func (c Calibration) agePhrase() string {
	days, ok := c.AgeDays()
	if !ok {
		return ""
	}
	ago := "today"
	switch {
	case days == 1:
		ago = "1 day ago"
	case days > 1:
		ago = fmt.Sprintf("%d days ago", days)
	}
	if c.StaleRatio() {
		return ", stale: measured " + ago
	}
	return ", measured " + ago
}
