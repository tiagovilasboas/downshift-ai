// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"cmp"
	"slices"
	"time"
)

// resetTolerance absorbs jitter in a provider's reset time.
const resetTolerance = 5 * time.Minute

// SessionDraw is one session's part of a window. Attribution is approximate:
// sessions drawing at once share one limit.
type SessionDraw struct {
	Session string    `json:"session,omitempty"`
	Points  float64   `json:"points_approx"`
	First   time.Time `json:"first_reading"`
	Last    time.Time `json:"last_reading"`
}

// WindowDraw is the percentage points drawn from one window since a time.
type WindowDraw struct {
	Window   string        `json:"window"`
	Points   float64       `json:"points"`
	Latest   float64       `json:"latest_used_percent"`
	Sessions []SessionDraw `json:"sessions"`
}

// Draws sums, per window, the rise of one harness's used percentage since
// since. Within a window only a new high counts, so a stale reading from an
// idle session adds nothing. A reset counts nothing, never a negative draw:
// the total is a lower bound.
func Draws(entries []LedgerEntry, harness string, since time.Time) []WindowDraw {
	sorted := slices.Clone(entries)
	slices.SortStableFunc(sorted, func(a, b LedgerEntry) int { return a.At.Compare(b.At) })
	high := map[string]LedgerWindow{}
	sums := map[string]*WindowDraw{}
	sessions := map[[2]string]*SessionDraw{}
	for _, e := range sorted {
		if e.Harness != harness {
			continue
		}
		for _, w := range e.Windows {
			prev, seen := high[w.ID]
			points, stale := 0.0, false
			switch {
			case !seen:
			case !w.Reset.IsZero() && !prev.Reset.IsZero() && w.Reset.Sub(prev.Reset) > resetTolerance:
			case !w.Reset.IsZero() && !prev.Reset.IsZero() && prev.Reset.Sub(w.Reset) > resetTolerance:
				stale = true
			case w.Used >= prev.Used:
				points = w.Used - prev.Used
			case w.Reset.IsZero() || prev.Reset.IsZero():
				// A drop with no reset time to compare is a reset.
			default:
				stale = true
			}
			if !stale {
				high[w.ID] = w
			}
			if e.At.Before(since) {
				continue
			}
			sum := sums[w.ID]
			if sum == nil {
				sum = &WindowDraw{Window: w.ID}
				sums[w.ID] = sum
			}
			sum.Points += points
			sum.Latest = high[w.ID].Used
			key := [2]string{w.ID, e.Session}
			s := sessions[key]
			if s == nil {
				s = &SessionDraw{Session: e.Session, First: e.At}
				sessions[key] = s
			}
			s.Points += points
			s.Last = e.At
		}
	}
	for key, s := range sessions {
		sums[key[0]].Sessions = append(sums[key[0]].Sessions, *s)
	}
	out := make([]WindowDraw, 0, len(sums))
	for _, sum := range sums {
		slices.SortFunc(sum.Sessions, func(a, b SessionDraw) int {
			return cmp.Or(cmp.Compare(b.Points, a.Points), b.Last.Compare(a.Last), cmp.Compare(a.Session, b.Session))
		})
		out = append(out, *sum)
	}
	slices.SortFunc(out, func(a, b WindowDraw) int { return cmp.Compare(a.Window, b.Window) })
	return out
}
