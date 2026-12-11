// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"hash/fnv"
	"sort"
	"time"
)

// Steps you followed: while a step applies over the fixed window, each report
// refreshes the step's own metric over the window just ended; when a report
// finds the step no longer applies over that window, with enough activity in
// it, it records that time; the judge (next_steps_judge.go) then compares the
// metric over an equal window after. Before/after only: nothing controls for
// other changes. The record holds step ids, a harness name, numbers and
// times: never a tool, server, command or path.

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

// StepRecord is one shown step's state. Times are Unix seconds. Before is the
// metric over the window ending at BeforeAt (0 in older files: ShownAt);
// FollowedAt is 0 while the step is pending (still applies, or stopped with
// too little activity to tell).
type StepRecord struct {
	StepKey
	ShownAt    int64       `json:"shown_at"`
	WindowSecs int64       `json:"window_s"`
	Before     StepMeasure `json:"before"`
	BeforeAt   int64       `json:"before_at,omitempty"`
	FollowedAt int64       `json:"followed_at,omitempty"`
}

// StepsNow is what this report knows over the fixed window ending now: the
// steps it shows, the steps the facts still call for, and each step's own
// metric over that window.
type StepsNow struct {
	Shown   []StepKey
	Applies map[StepKey]bool
	Latest  func(StepKey) StepMeasure
}

// stepRecordKeep is how long a followed step stays in the file and the report.
const stepRecordKeep = 90 * 24 * time.Hour

// stepBeforeMaxAge bounds a pending record's before: a step that stopped
// applying with its before older than this (no report refreshed it) leaves,
// since a stale before against a fresh after is no measurement.
const stepBeforeMaxAge = 14 * 24 * time.Hour

func (r StepRecord) beforeEnd() int64 {
	if r.BeforeAt != 0 {
		return r.BeforeAt
	}
	return r.ShownAt
}

// SubjectHash is the stored stand-in for a step's object name.
func SubjectHash(name string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return h.Sum32()
}

// UpdateStepRecords is the next state of the file.
//   - A pending record whose step still applies gets its before refreshed to
//     the window ending now, so the before is the window just before the step
//     stopped applying.
//   - A pending record whose step no longer applies is marked followed now
//     only when the window ending now has at least the step's fewest units
//     (a quiet stretch is not a change); otherwise it stays pending, and it
//     leaves once its before is older than stepBeforeMaxAge.
//   - A followed record whose step applies again is dropped (the dev went
//     back, so nothing is credited) and recorded afresh if shown.
//   - A shown step that applies, with no record, is recorded with its metric,
//     unless that metric has no units (nothing to compare against).
//   - Followed records older than stepRecordKeep leave.
//
// Pure: now is passed in.
func UpdateStepRecords(prev []StepRecord, cur StepsNow, now time.Time, window time.Duration) []StepRecord {
	latest := func(k StepKey) StepMeasure {
		if cur.Latest == nil {
			return StepMeasure{}
		}
		return cur.Latest(k)
	}
	seen := map[StepKey]bool{}
	var out []StepRecord
	for _, r := range prev {
		if seen[r.StepKey] {
			continue
		}
		applies := cur.Applies[r.StepKey]
		switch {
		case applies && r.FollowedAt != 0:
			continue
		case applies:
			if m := latest(r.StepKey); m.Units > 0 {
				r.Before, r.BeforeAt, r.WindowSecs = m, now.Unix(), int64(window/time.Second)
			}
		case r.FollowedAt == 0:
			if now.Sub(time.Unix(r.beforeEnd(), 0)) > stepBeforeMaxAge {
				continue
			}
			if latest(r.StepKey).Units >= followedSpec(r.ID, 0).min {
				r.FollowedAt = now.Unix()
			}
		case now.Sub(time.Unix(r.FollowedAt, 0)) > stepRecordKeep:
			continue
		}
		seen[r.StepKey] = true
		out = append(out, r)
	}
	for _, k := range cur.Shown {
		if seen[k] || !cur.Applies[k] {
			continue
		}
		m := latest(k)
		if m.Units <= 0 {
			continue
		}
		seen[k] = true
		out = append(out, StepRecord{StepKey: k, ShownAt: now.Unix(), WindowSecs: int64(window / time.Second), Before: m, BeforeAt: now.Unix()})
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
