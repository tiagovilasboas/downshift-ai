// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"hash/fnv"
	"sort"
	"time"
)

// Steps you followed: when the report shows a step it records the step's own
// metric over the window just before; when a later report finds the step no
// longer applies it records that time; the judge (next_steps_judge.go) then
// compares the metric over an equal window after. The record holds step ids,
// a harness name, numbers and times: never a tool, server, command or path.

// StepMeasure is a step's own metric over a window: Value summed over the
// window, Units the normaliser (sessions, runs, commands or child runs), so a
// quieter week is not read as a saving.
type StepMeasure struct {
	Value float64 `json:"value"`
	Units int     `json:"units"`
}

// StepKey names a shown step for one harness. Subject is a hash of the step's
// object when the step names one (the MCP server of unused-mcp-server), 0
// otherwise; the name itself is never stored.
type StepKey struct {
	ID      string `json:"id"`
	Harness string `json:"harness"`
	Subject uint32 `json:"subject,omitempty"`
}

// StepRecord is one shown step's state. Times are Unix seconds; FollowedAt is
// 0 while the step still applies.
type StepRecord struct {
	StepKey
	ShownAt    int64       `json:"shown_at"`
	WindowSecs int64       `json:"window_s"`
	Before     StepMeasure `json:"before"`
	FollowedAt int64       `json:"followed_at,omitempty"`
}

// ShownStep is a step the report shows now, with its metric over the window
// that ends now.
type ShownStep struct {
	Key    StepKey
	Before StepMeasure
}

// stepRecordKeep is how long a followed step stays in the file and the report.
const stepRecordKeep = 90 * 24 * time.Hour

// SubjectHash is the stored stand-in for a step's object name.
func SubjectHash(name string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return h.Sum32()
}

// UpdateStepRecords is the next state of the file. A record whose step no
// longer applies is marked followed now; a followed record whose step applies
// again is dropped (the dev went back, so nothing is credited) and recorded
// afresh if shown; a shown step with no record is recorded with its before
// metric, unless that metric has no units (nothing to compare against).
// Followed records older than stepRecordKeep leave. Pure: now is passed in.
func UpdateStepRecords(prev []StepRecord, shown []ShownStep, applies map[StepKey]bool, now time.Time, window time.Duration) []StepRecord {
	seen := map[StepKey]bool{}
	var out []StepRecord
	for _, r := range prev {
		if seen[r.StepKey] {
			continue
		}
		switch {
		case applies[r.StepKey] && r.FollowedAt != 0:
			continue
		case !applies[r.StepKey] && r.FollowedAt == 0:
			r.FollowedAt = now.Unix()
		case r.FollowedAt != 0 && now.Sub(time.Unix(r.FollowedAt, 0)) > stepRecordKeep:
			continue
		}
		seen[r.StepKey] = true
		out = append(out, r)
	}
	for _, s := range shown {
		if seen[s.Key] || s.Before.Units <= 0 {
			continue
		}
		seen[s.Key] = true
		out = append(out, StepRecord{StepKey: s.Key, ShownAt: now.Unix(), WindowSecs: int64(window / time.Second), Before: s.Before})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].ShownAt != out[j].ShownAt {
			return out[i].ShownAt < out[j].ShownAt
		}
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		return out[i].Harness < out[j].Harness
	})
	return out
}

// AfterWindow is the equal window after the step stopped applying, cut at
// now while it is still filling. Zero length when the step still applies.
func (r StepRecord) AfterWindow(now time.Time) (from, to time.Time) {
	if r.FollowedAt == 0 {
		return now, now
	}
	from = time.Unix(r.FollowedAt, 0)
	to = from.Add(time.Duration(r.WindowSecs) * time.Second)
	if now.Before(to) {
		to = now
	}
	if to.Before(from) {
		to = from
	}
	return from, to
}
