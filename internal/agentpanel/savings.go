// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"fmt"
	"math"
	"strings"
)

// Row is one labelled figure of a card.
type Row struct {
	Key   string `json:"key,omitempty"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// Card is a titled list of rows.
type Card struct {
	Title string `json:"title"`
	Rows  []Row  `json:"rows"`
}

// Tile is one of the desktop pane's three tiles (overview.tsx).
type Tile struct {
	Label     string `json:"label"`
	Value     string `json:"value"`
	Color     string `json:"color,omitempty"`
	Note      string `json:"note"`
	NoteColor string `json:"note_color,omitempty"`
}

// Savings is savings.ts savingsOf for one harness. A figure Downshift did not
// observe is left out, never shown as 0; nil when none was observed.
func Savings(sp Speaker, snap *Snapshot, harness string) *Card {
	if snap == nil {
		return nil
	}
	var rows []Row
	if c := snap.Compactor; c != nil && c.Commands > 0 {
		rows = append(rows, Row{"tokens", sp.T("savings.tokens"), "~" + sp.Tokens(c.Tokens) + "*"})
	}
	for _, b := range snap.BelowSession {
		if b.Harness != harness || !b.Observed {
			continue
		}
		if b.Billable > 0 {
			rows = append(rows, Row{"lighter", sp.T("savings.lighter"), fmt.Sprintf("%d%%", Round(100*float64(b.BelowBillable)/float64(b.Billable)))})
		}
		if q := b.Quota; q != nil && q.Session > 0 {
			share := 100 * (q.Session - q.Ran) / q.Session
			key := "routing.quotaLower"
			if share < 0 {
				key = "routing.quotaHigher"
			}
			rows = append(rows, Row{"quota", sp.T("savings.quota"), sp.T(key, "pct", sp.Decimal(math.Abs(share), 0))})
		}
		break
	}
	isSession := len(rows) > 0
	for _, e := range snap.Efficiency.Harnesses {
		if e.Harness != harness || e.Ended <= 0 {
			continue
		}
		label := sp.T("savings.rework")
		if isSession {
			label = sp.T("savings.rework30")
		}
		rows = append(rows, Row{"rework", label, sp.T("savings.reworkValue", "pct", Round(e.ReworkRatio*100), "reworked", e.Reworked, "ended", e.Ended)})
		break
	}
	if len(rows) == 0 {
		return nil
	}
	scope := sp.T("scope.days30")
	if isSession {
		scope = sp.T("scope.session")
	}
	return &Card{Title: sp.T("savings.title", "scope", scope), Rows: rows}
}

func valueOf(c *Card, key string) (string, bool) {
	if c != nil {
		for _, r := range c.Rows {
			if r.Key == key {
				return r.Value, true
			}
		}
	}
	return "", false
}

// Tiles is overview.tsx tiles: agents, tokens saved, on a lighter model.
func Tiles(sp Speaker, snap *Snapshot, c Counts, savings *Card) []Tile {
	missing := sp.T("tile.unavailable")
	if snap != nil {
		missing = sp.T("tile.noRuns")
	}
	agents := Tile{Label: sp.T("tile.agents"), Value: fmt.Sprintf("%d / %d", c.Active, c.Total), Note: sp.T("tile.agentsNote")}
	if c.Active > 0 {
		agents.Color = "accent"
	}
	var notes []string
	if c.Failed > 0 {
		notes = append(notes, sp.T("tile.failed", "n", c.Failed))
		agents.NoteColor = "fail"
	}
	if c.Stale > 0 {
		notes = append(notes, sp.T("tile.stale", "n", c.Stale))
	}
	if len(notes) > 0 {
		agents.Note = strings.Join(notes, " · ")
	}
	saved := Tile{Label: sp.T("tile.saved"), Value: "—", Note: missing}
	if v, ok := valueOf(savings, "tokens"); ok {
		saved.Value, saved.Color, saved.Note = v, "warn", sp.T("tile.savedNote")
	}
	lighter := Tile{Label: sp.T("tile.lighter"), Value: "—", Note: missing}
	if snap != nil {
		lighter.Note = sp.T("tile.notMeasured")
	}
	if v, ok := valueOf(savings, "lighter"); ok {
		lighter.Value, lighter.Color, lighter.Note = v, "accent", sp.T("tile.lighterNote")
	}
	return []Tile{agents, saved, lighter}
}

// Efficiency is desktop/savings.tsx efficiencyPanel: quota and rework only,
// the rework row always naming its window; nil when neither was observed.
func Efficiency(sp Speaker, savings *Card) *Card {
	var rows []Row
	if savings != nil {
		for _, r := range savings.Rows {
			switch r.Key {
			case "quota":
				rows = append(rows, r)
			case "rework":
				rows = append(rows, Row{"rework", sp.T("savings.rework30"), r.Value})
			}
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return &Card{Title: sp.T("efficiency.title"), Rows: rows}
}

// Compactor is the Details card: runs, tokens saved and the per-model split.
func Compactor(sp Speaker, snap *Snapshot, harness string) *Card {
	if snap == nil || snap.Compactor == nil || snap.Compactor.Commands == 0 {
		return nil
	}
	c := snap.Compactor
	rows := []Row{
		{Label: sp.T("compactor.runs"), Value: sp.T("compactor.runsValue", "runs", c.Commands, "compacted", c.Compacted)},
		{Label: sp.T("compactor.tokens"), Value: "~" + sp.Tokens(c.Tokens) + "*"},
	}
	if used, ok := snap.WeeklyUsed[harness]; ok {
		rows = append(rows, Row{Label: sp.T("compactor.weekly"), Value: fmt.Sprintf("%d%%", Round(used))})
	}
	for _, m := range c.ByModel {
		ratio := m.Ratio.BytesPerToken
		if ratio == 0 {
			ratio = 4
		}
		rows = append(rows, Row{Label: Clean(m.Harness, 40) + " / " + Clean(sp.ModelName(m.Model), 60),
			Value: "~" + sp.Tokens(m.Tokens) + "* · " + sp.Decimal(ratio, 2) + " B/tok"})
	}
	return &Card{Title: sp.T("report.compactor", "scope", sp.T("scope.session")), Rows: rows}
}
