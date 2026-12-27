// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"sort"
	"time"
)

// Status of a followed step's measurement.
const (
	FollowedMeasured        = "measured"
	FollowedTooLittle       = "too little data"
	FollowedNotAttributable = "not attributable"
)

// FollowedStep is one step that stopped applying after the report showed it:
// its own metric per unit before (the window just before it stopped applying) and after
// (an equal window from when it stopped applying, still filling until it is
// full). Before and After are set only when Status is measured.
type FollowedStep struct {
	ID          string  `json:"id"`
	Harness     string  `json:"harness"`
	Step        string  `json:"step"`
	Shown       string  `json:"shown"`
	Followed    string  `json:"followed"`
	Status      string  `json:"status"`
	Kind        string  `json:"kind"`
	Unit        string  `json:"unit"`
	Before      float64 `json:"before"`
	After       float64 `json:"after"`
	Per         string  `json:"per"`
	BeforeUnits int     `json:"before_units"`
	AfterUnits  int     `json:"after_units"`
	MinUnits    int     `json:"min_units"`
	WindowDays  float64 `json:"window_days"`
	AfterDays   float64 `json:"after_days"`
	// ChangedWith is the other step of the same harness and area that
	// stopped applying in the same period, when Status is not attributable.
	ChangedWith string `json:"changed_with,omitempty"`
}

// followSpec is how a step's metric reads: the label, the unit of the per-unit
// figure, its scale from the stored value, what a unit is, the fewest units
// each window needs, the kind, how the figure prints and the area whose steps
// move each other's metric (two followed in the same period are not
// attributable).
type followSpec struct {
	label, unit, per string
	scale            float64
	min              int
	kind, format     string
	area             string
}

// Figure formats.
const (
	formatTokens = "tokens"
	formatBytes  = "bytes"
	formatNumber = "number"
)

// followedSpec is the spec of a step id; ratio is the harness's calibrated
// characters per token (0: none), used by the two context-size steps.
func followedSpec(id string, ratio float64) followSpec {
	switch id {
	case StepDenyUnusedTools, StepUnusedMCP, StepRareMCP:
		s := followSpec{label: "deny the unused built-in tools", per: "sessions", min: 5, area: "tools"}
		switch id {
		case StepUnusedMCP:
			s.label, s.area = "disable the unused MCP server", "mcp"
		case StepRareMCP:
			s.label, s.area = "defer or disable the rarely used MCP server", "mcp"
		}
		if ratio > 0 {
			s.unit, s.scale, s.kind, s.format = "cache-read tokens per turn", 1/ratio, KindTokens, formatTokens
		} else {
			s.unit, s.scale, s.kind, s.format = "characters of definitions per turn", 1, KindUnmeasured, formatNumber
		}
		return s
	case StepShellChains:
		return followSpec{label: "run test, build and git commands outside pipes and chains", unit: "unwrapped per 100 allowlisted commands",
			per: "commands", scale: 100, min: 20, kind: KindUnmeasured, format: formatNumber, area: "exec"}
	case StepUncutOutput:
		return followSpec{label: "cut the output that passed uncut", unit: "bytes the model saw uncut per run",
			per: "runs", scale: 1, min: 20, kind: KindUnmeasured, format: formatBytes, area: "exec"}
	case StepRepeatedOutput:
		return followSpec{label: "stop repeating the same output", unit: "bytes of repeated output seen per stored run",
			per: "stored runs", scale: 1, min: 20, kind: KindUnmeasured, format: formatBytes, area: "exec"}
	case StepMainWork:
		return followSpec{label: "delegate main-session work to a small tier", unit: "frontier read/search/shell calls per main session",
			per: "sessions", scale: 1, min: 5, kind: KindQuota, format: formatNumber, area: "delegation"}
	case StepEffort:
		return followSpec{label: "choose low effort for small-tier children", unit: "% of small-tier child runs at medium effort or higher",
			per: "child runs", scale: 100, min: 10, kind: KindUnmeasured, format: formatNumber, area: "delegation"}
	}
	return followSpec{label: id, unit: "per unit", per: "units", scale: 1, min: 5, kind: KindUnmeasured, format: formatNumber, area: id}
}

// JudgeFollowed lists the followed records, newest first. after measures a
// record's metric over its AfterWindow and returns the harness's characters
// per token (0 when not calibrated or not a context-size step). A step that
// stopped applying in the same period as another step of the same harness and
// area is not attributable; a window under its spec's units is too little data.
func JudgeFollowed(recs []StepRecord, after func(StepRecord) (StepMeasure, float64), now time.Time) []FollowedStep {
	out := []FollowedStep{}
	byTime := append([]StepRecord(nil), recs...)
	sort.SliceStable(byTime, func(i, j int) bool { return byTime[i].FollowedAt > byTime[j].FollowedAt })
	for _, r := range byTime {
		if r.FollowedAt == 0 {
			continue
		}
		m, ratio := after(r)
		sp := followedSpec(r.ID, ratio)
		from, to := r.AfterWindow(now)
		f := FollowedStep{
			ID: r.ID, Harness: r.Harness, Step: sp.label, Kind: sp.kind, Unit: sp.unit, Per: sp.per,
			Shown: dateOf(r.ShownAt), Followed: dateOf(r.FollowedAt),
			BeforeUnits: r.Before.Units, AfterUnits: m.Units, MinUnits: sp.min,
			WindowDays: days(time.Duration(r.WindowSecs) * time.Second), AfterDays: days(to.Sub(from)),
		}
		switch other, ok := sameAreaFollowed(r, recs); {
		case ok:
			f.Status, f.ChangedWith = FollowedNotAttributable, other
		case r.Before.Units < sp.min || m.Units < sp.min:
			f.Status = FollowedTooLittle
		default:
			f.Status = FollowedMeasured
			f.Before = r.Before.Value / float64(r.Before.Units) * sp.scale
			f.After = m.Value / float64(m.Units) * sp.scale
		}
		out = append(out, f)
	}
	return out
}

// sameAreaFollowed finds another followed step of the same harness and area
// whose shown-to-followed period overlaps r's: either could explain the change.
func sameAreaFollowed(r StepRecord, recs []StepRecord) (string, bool) {
	area := followedSpec(r.ID, 0).area
	for _, o := range recs {
		if o.FollowedAt == 0 || o.Harness != r.Harness || o.ID == r.ID || followedSpec(o.ID, 0).area != area {
			continue
		}
		if o.ShownAt <= r.FollowedAt && r.ShownAt <= o.FollowedAt {
			return o.ID, true
		}
	}
	return "", false
}

func dateOf(unix int64) string { return time.Unix(unix, 0).UTC().Format("2006-01-02") }

func days(d time.Duration) float64 {
	return float64(int64(d.Hours()*10/24)) / 10
}
