// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"fmt"
	"io"
	"sort"
)

// Consistency classes across the repeats of one task.
const (
	AllPass = "all-pass"
	Flaky   = "flaky"
	AllFail = "all-fail"
)

// TaskSummary aggregates the repeats of one task.
type TaskSummary struct {
	TaskID       string  `json:"task_id"`
	Runs         int     `json:"runs"`
	Passes       int     `json:"passes"`
	PassRate     float64 `json:"pass_rate"`
	Consistency  string  `json:"consistency"`
	MedianWallMS int64   `json:"median_wall_ms"`
}

// Report is the JSON results file: every run plus the per-task summary.
// Interrupted means a cancel stopped the eval before every planned run ended.
type Report struct {
	Interrupted bool          `json:"interrupted,omitempty"`
	Runs        []Result      `json:"runs"`
	Summary     []TaskSummary `json:"summary"`
}

// NewReport builds the report of results out of planned runs.
func NewReport(results []Result, planned int) Report {
	return Report{Interrupted: Finished(results) < planned, Runs: results, Summary: Summarize(results)}
}

// Finished counts the runs that were judged, not cut short by a cancel.
func Finished(results []Result) int {
	n := 0
	for _, r := range results {
		if !r.Cancelled {
			n++
		}
	}
	return n
}

// Summarize groups results by task, in first-seen order. A run cut short by a
// cancel is neither a pass nor a fail, so it is left out.
func Summarize(results []Result) []TaskSummary {
	var order []string
	byTask := map[string][]Result{}
	for _, r := range results {
		if r.Cancelled {
			continue
		}
		if _, ok := byTask[r.TaskID]; !ok {
			order = append(order, r.TaskID)
		}
		byTask[r.TaskID] = append(byTask[r.TaskID], r)
	}
	out := make([]TaskSummary, 0, len(order))
	for _, id := range order {
		rs := byTask[id]
		s := TaskSummary{TaskID: id, Runs: len(rs)}
		times := make([]int64, 0, len(rs))
		for _, r := range rs {
			if r.Pass {
				s.Passes++
			}
			times = append(times, r.WallMS)
		}
		s.PassRate = float64(s.Passes) / float64(s.Runs)
		s.Consistency = Classify(s.Passes, s.Runs)
		s.MedianWallMS = median(times)
		out = append(out, s)
	}
	return out
}

// Classify names the consistency of passes out of runs.
func Classify(passes, runs int) string {
	switch {
	case runs > 0 && passes == runs:
		return AllPass
	case passes == 0:
		return AllFail
	default:
		return Flaky
	}
}

func median(v []int64) int64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]int64(nil), v...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	m := len(s) / 2
	if len(s)%2 == 1 {
		return s[m]
	}
	return (s[m-1] + s[m]) / 2
}

// WriteText prints the plain summary: one line per task and a total.
func WriteText(w io.Writer, sum []TaskSummary) {
	runs, passes := 0, 0
	for _, s := range sum {
		fmt.Fprintf(w, "%-24s %d/%d pass (%3.0f%%)  %-8s  median %.1fs\n",
			s.TaskID, s.Passes, s.Runs, s.PassRate*100, s.Consistency, float64(s.MedianWallMS)/1000)
		runs += s.Runs
		passes += s.Passes
	}
	rate := 0.0
	if runs > 0 {
		rate = float64(passes) / float64(runs) * 100
	}
	fmt.Fprintf(w, "total: %d/%d runs pass (%.0f%%) across %d tasks\n", passes, runs, rate, len(sum))
}
