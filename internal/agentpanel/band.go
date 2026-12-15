// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Part is a run of one style inside a band segment.
type Part struct {
	Text  string `json:"text"`
	Color string `json:"color,omitempty"`
	Bold  bool   `json:"bold"`
}

// Segment is one band segment (band.tsx Segment).
type Segment struct {
	Key   string `json:"key"`
	Text  string `json:"text"`
	Parts []Part `json:"parts"`
}

const workingCells = 24 // band.tsx WORKING_CELLS

func segment(key string, parts ...Part) Segment {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p.Text)
	}
	return Segment{Key: key, Text: b.String(), Parts: parts}
}

// brandText is band.tsx brandText: "Downshift - v0.23.0", or "Downshift".
func brandText(version string) string {
	v := strings.TrimSpace(version)
	if v == "" || v == "dev" {
		return "Downshift"
	}
	if v[0] >= '0' && v[0] <= '9' {
		v = "v" + v
	}
	return "Downshift - " + v
}

// Band is band.tsx bandSegments: brand, tasks, agents, the task in progress,
// blocked tasks and the Compactor's saving.
func Band(sp Speaker, snap *Snapshot, tasks []Task, agents []Agent) []Segment {
	brand := []Part{{Text: "◆ ", Color: "accent"}, {Text: brandText(versionOf(snap)), Bold: true}}
	if snap != nil && snap.UpdateAvailable && strings.TrimSpace(snap.Latest) != "" {
		brand = append(brand, Part{Text: " ↑ " + strings.TrimSpace(snap.Latest), Color: "warn"})
	}
	segs := []Segment{segment("brand", brand...), segment("tasks", taskParts(sp, progressOf(tasks), 8)...)}
	c := countOf(agents)
	active := Part{Text: fmt.Sprint(c.Active), Bold: true}
	if c.Active > 0 {
		active.Color = "accent"
	}
	parts := []Part{{Text: sp.T("band.agents") + " "}, active, {Text: " " + sp.TN("band.active", c.Active)}}
	if c.Failed > 0 {
		parts = append(parts, Part{Text: " · " + sp.T("band.failed", "n", c.Failed), Color: "fail"})
	}
	segs = append(segs, segment("agents", parts...))
	var working []Task
	for _, t := range tasks {
		if t.Status == Running {
			working = append(working, t)
		}
	}
	if len(working) > 0 {
		w := []Part{{Text: "↳ ", Color: "muted"}, {Text: fit(Clean(working[0].Label, 80), workingCells)}}
		if len(working) > 1 {
			w = append(w, Part{Text: fmt.Sprintf(" +%d", len(working)-1), Color: "muted"})
		}
		segs = append(segs, segment("working", w...))
	}
	if p := progressOf(tasks); p.Blocked > 0 {
		segs = append(segs, segment("blocked", Part{Text: sp.TN("tasks.blocked", p.Blocked), Color: "warn"}))
	}
	return append(segs, segment("compact", compactParts(sp, snap)...))
}

func versionOf(snap *Snapshot) string {
	if snap == nil {
		return ""
	}
	return snap.Version
}

// compactParts: a saving in WARN; none shows compacted/commands muted, so a
// zero reads as a count, not a defect; Downshift n/a when it was not read.
func compactParts(sp Speaker, snap *Snapshot) []Part {
	if snap == nil || snap.Compactor == nil {
		return []Part{{Text: sp.T("band.downshiftNa"), Color: "muted"}}
	}
	c := snap.Compactor
	if c.Tokens > 0 {
		return []Part{{Text: sp.T("band.compact") + " "}, {Text: "~" + sp.Tokens(c.Tokens) + "*", Color: "warn", Bold: true}}
	}
	if c.Commands > 0 {
		return []Part{{Text: fmt.Sprintf("%s %d/%d", sp.T("band.compact"), c.Compacted, c.Commands), Color: "muted"}}
	}
	return []Part{{Text: sp.T("band.compact") + " —", Color: "muted"}}
}

func taskParts(sp Speaker, p progress, cells int) []Part {
	if p.Total == 0 {
		return []Part{{Text: sp.T("band.tasks") + " —", Color: "muted"}}
	}
	fill, track := meter(cells, p.Percent)
	return []Part{
		{Text: sp.T("band.tasks") + " "}, {Text: fmt.Sprintf("%d/%d", p.Completed, p.Total), Bold: true},
		{Text: " "}, {Text: fill, Color: "accent"}, {Text: track, Color: "muted"},
		{Text: fmt.Sprintf(" %d%%", *p.Percent), Color: "accent"},
	}
}

// Fitted is band.tsx fitted: the least needed segments give way first until
// the row fits; the brand never does.
func Fitted(segs []Segment, columns int) []Segment {
	row := segs
	for _, key := range []string{"working", "blocked", "compact", "agents", "tasks"} {
		if width(row) <= columns {
			break
		}
		var kept []Segment
		for _, s := range row {
			if s.Key != key {
				kept = append(kept, s)
			}
		}
		row = kept
	}
	return row
}

func width(row []Segment) int {
	n := 0
	for i, s := range row {
		n += utf8.RuneCountInString(s.Text)
		if i > 0 {
			n += 3
		}
	}
	return n
}

// Line joins segments with the band's separator.
func Line(segs []Segment) string {
	texts := make([]string, len(segs))
	for i, s := range segs {
		texts[i] = s.Text
	}
	return strings.Join(texts, " │ ")
}
