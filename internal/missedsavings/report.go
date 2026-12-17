// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"math"
	"sort"
)

// Coverage measures compacted tool output against total tool output in bytes,
// separated into Bash and non-Bash tool calls.
type Coverage struct {
	BashCompactedBytes    int64   `json:"bash_compacted_bytes"`
	BashTotalBytes        int64   `json:"bash_total_bytes"`
	BashCoveragePct       float64 `json:"bash_coverage_pct"`
	NonBashCompactedBytes int64   `json:"non_bash_compacted_bytes"`
	NonBashTotalBytes     int64   `json:"non_bash_total_bytes"`
	NonBashCoveragePct    float64 `json:"non_bash_coverage_pct"`
	TotalCompactedBytes   int64   `json:"total_compacted_bytes"`
	TotalOutputBytes      int64   `json:"total_output_bytes"`
	TotalCoveragePct      float64 `json:"total_coverage_pct"`
}

// Stat counts commands for one harness or for all of them.
type Stat struct {
	Harness           string         `json:"harness,omitempty"`
	Commands          int            `json:"commands"`
	Wrapped           int            `json:"wrapped"`
	Bare              int            `json:"bare"`
	BareBytes         int64          `json:"bare_bytes"`
	Skipped           int            `json:"skipped"`
	DuplicatesSkipped int            `json:"duplicates_skipped,omitempty"`
	Coverage          Coverage       `json:"coverage"`
	SkipReason        map[string]int `json:"skipped_by_reason"`
	// MetacharKind splits the metachar skips by execwrap.MetacharKind.
	MetacharKind map[string]int `json:"metachar_by_kind"`
	// SkipStage splits the metachar and not_allowlisted skips by
	// execwrap.SkipRefusedStage, the precise refusal.
	SkipStage map[string]int `json:"skipped_by_stage"`
	// SkippedBytes, SkipReasonBytes and SkipStageBytes sum the result size of
	// the skipped commands whose output no post-run cut reached: what each
	// refusal leaves on the table.
	SkippedBytes    int64            `json:"skipped_bytes"`
	SkipReasonBytes map[string]int64 `json:"skipped_by_reason_bytes"`
	SkipStageBytes  map[string]int64 `json:"skipped_by_stage_bytes"`
	// Turns says how the main session's turns that edited code ended.
	Turns Turns `json:"turns"`
	// Advisor counts the main model's calls to an advisor model (advisor.go).
	Advisor Advisor `json:"advisor"`
	// Reopen counts reads of cut output back by roads other than retrieve.
	Reopen Reopen `json:"reopen"`
}

// Missed is one group of bare, compactible commands: a family plus the first
// word of the command. Counts and bytes only.
type Missed struct {
	Family string `json:"family"`
	Binary string `json:"binary"`
	Count  int    `json:"count"`
	Bytes  int64  `json:"bytes"`
}

// Report is the whole answer. It holds no command text.
type Report struct {
	Since     string   `json:"since"`
	Files     int      `json:"files_scanned"`
	Dedup     bool     `json:"dedup,omitempty"`
	Total     Stat     `json:"total"`
	Harnesses []Stat   `json:"harnesses"`
	Top       []Missed `json:"top_missed"`
}

type missKey struct{ family, binary string }

// tally accumulates one harness while its files stream by.
type tally struct {
	stat        Stat
	miss        map[missKey]*Missed
	advisor     advisorParser
	advisorSeen map[string]bool
	reopen      *reopenTracker
}

func newTally(harness string) *tally {
	return &tally{
		stat: Stat{Harness: harness, SkipReason: map[string]int{}, MetacharKind: map[string]int{}, SkipStage: map[string]int{},
			SkipReasonBytes: map[string]int64{}, SkipStageBytes: map[string]int64{}},
		miss: map[missKey]*Missed{}, reopen: newReopenTracker(),
		advisor: advisorParsers[harness], advisorSeen: map[string]bool{},
	}
}

// add records one command with the byte size of its result (0 when unknown)
// and whether the result carries a post-run compaction marker.
func (t *tally) add(c Class, bytes int64, compacted bool) {
	t.stat.Commands++
	t.stat.Coverage.BashTotalBytes += bytes
	switch c.Kind {
	case KindWrapped:
		t.stat.Wrapped++
		t.stat.Coverage.BashCompactedBytes += bytes
	case KindBare:
		if compacted {
			t.stat.Wrapped++
			t.stat.Coverage.BashCompactedBytes += bytes
			return
		}
		t.stat.Bare++
		t.stat.BareBytes += bytes
		k := missKey{c.Family, c.Binary}
		m := t.miss[k]
		if m == nil {
			m = &Missed{Family: c.Family, Binary: c.Binary}
			t.miss[k] = m
		}
		m.Count++
		m.Bytes += bytes
	default:
		t.stat.Skipped++
		t.stat.SkipReason[c.Reason]++
		if c.Meta != "" {
			t.stat.MetacharKind[c.Meta]++
		}
		if c.Stage != "" {
			t.stat.SkipStage[c.Stage]++
		}
		if compacted {
			t.stat.Coverage.BashCompactedBytes += bytes
			return
		}
		t.stat.SkippedBytes += bytes
		t.stat.SkipReasonBytes[c.Reason] += bytes
		if c.Stage != "" {
			t.stat.SkipStageBytes[c.Stage] += bytes
		}
	}
}

// addNonBash records the output bytes of one non-Bash tool call and counts it
// as compacted when its result carries a compaction marker.
func (t *tally) addNonBash(bytes int64, compacted bool) {
	t.stat.Coverage.NonBashTotalBytes += bytes
	if compacted {
		t.stat.Coverage.NonBashCompactedBytes += bytes
	}
}

// merge folds the tallies into a Report with the top n missed groups.
func merge(since string, files int, dedup bool, tallies []*tally, n int) Report {
	r := Report{Since: since, Files: files, Dedup: dedup, Harnesses: []Stat{}, Top: []Missed{}}
	r.Total.SkipReason = map[string]int{}
	r.Total.MetacharKind = map[string]int{}
	r.Total.SkipStage = map[string]int{}
	r.Total.SkipReasonBytes = map[string]int64{}
	r.Total.SkipStageBytes = map[string]int64{}
	all := map[missKey]*Missed{}
	for _, t := range tallies {
		s := t.stat
		finalizeCoverage(&s.Coverage)
		r.Total.Turns.addAll(s.Turns)
		s.Turns.finish()
		r.Total.Advisor.addAll(s.Advisor)
		r.Total.Reopen.addAll(s.Reopen)
		s.Advisor.finish()
		r.Harnesses = append(r.Harnesses, s)
		r.Total.Commands += s.Commands
		r.Total.Wrapped += s.Wrapped
		r.Total.Bare += s.Bare
		r.Total.BareBytes += s.BareBytes
		r.Total.Skipped += s.Skipped
		r.Total.DuplicatesSkipped += s.DuplicatesSkipped
		r.Total.Coverage.BashCompactedBytes += s.Coverage.BashCompactedBytes
		r.Total.Coverage.BashTotalBytes += s.Coverage.BashTotalBytes
		r.Total.Coverage.NonBashCompactedBytes += s.Coverage.NonBashCompactedBytes
		r.Total.Coverage.NonBashTotalBytes += s.Coverage.NonBashTotalBytes
		for k, v := range s.SkipReason {
			r.Total.SkipReason[k] += v
		}
		for k, v := range s.MetacharKind {
			r.Total.MetacharKind[k] += v
		}
		for k, v := range s.SkipStage {
			r.Total.SkipStage[k] += v
		}
		r.Total.SkippedBytes += s.SkippedBytes
		addBytes(r.Total.SkipReasonBytes, s.SkipReasonBytes)
		addBytes(r.Total.SkipStageBytes, s.SkipStageBytes)
		for k, m := range t.miss {
			a := all[k]
			if a == nil {
				a = &Missed{Family: k.family, Binary: k.binary}
				all[k] = a
			}
			a.Count += m.Count
			a.Bytes += m.Bytes
		}
	}
	finalizeCoverage(&r.Total.Coverage)
	r.Total.Turns.finish()
	r.Total.Advisor.finish()
	for _, m := range all {
		r.Top = append(r.Top, *m)
	}
	sort.Slice(r.Top, func(i, j int) bool { return topLess(r.Top[i], r.Top[j]) })
	if n >= 0 && len(r.Top) > n {
		r.Top = r.Top[:n]
	}
	return r
}

func addBytes(dst, src map[string]int64) {
	for k, v := range src {
		dst[k] += v
	}
}

func finalizeCoverage(c *Coverage) {
	c.TotalCompactedBytes = c.BashCompactedBytes + c.NonBashCompactedBytes
	c.TotalOutputBytes = c.BashTotalBytes + c.NonBashTotalBytes
	c.BashCoveragePct = pct(c.BashCompactedBytes, c.BashTotalBytes)
	c.NonBashCoveragePct = pct(c.NonBashCompactedBytes, c.NonBashTotalBytes)
	c.TotalCoveragePct = pct(c.TotalCompactedBytes, c.TotalOutputBytes)
}

func pct(num, den int64) float64 {
	if den <= 0 {
		return 0
	}
	return math.Round(float64(num)*1000/float64(den)) / 10
}

// topLess orders by bytes, then count, then name, so output is stable.
func topLess(a, b Missed) bool {
	switch {
	case a.Bytes != b.Bytes:
		return a.Bytes > b.Bytes
	case a.Count != b.Count:
		return a.Count > b.Count
	case a.Family != b.Family:
		return a.Family < b.Family
	}
	return a.Binary < b.Binary
}
