// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"fmt"
	"strings"
)

// PaneLines is the pane as text, for a terminal or a surface that draws no
// pane (the mod's `/ds-agents summary`). all lists every agent; details adds
// the task list, each agent's models and the Compactor card.
func PaneLines(v View, all, details bool) []string {
	out := []string{"◆ Downshift  " + v.Pill}
	if v.Notice != nil {
		out = append(out, "  "+*v.Notice)
	}
	t := v.Tasks
	out = append(out, t.Title+" · "+t.Summary)
	if t.Now != nil {
		out = append(out, "  "+t.NowLabel+" "+*t.Now)
	}
	if len(t.Alerts) > 0 {
		out = append(out, "  "+strings.Join(t.Alerts, " · "))
	}
	if details {
		for _, i := range t.Items {
			out = append(out, "  "+i.Mark+" "+i.Label)
		}
	}
	a := v.Agents
	out = append(out, a.Title+" · "+a.Summary)
	list := a.Rows
	if all {
		list = a.All
	}
	if len(list) == 0 {
		out = append(out, "  "+a.Empty)
	} else {
		mark := "◇"
		if a.Root.Active {
			mark = "◆"
		}
		out = append(out, strings.TrimRight(fmt.Sprintf("  %s %s %s", mark, a.Root.Label, a.Root.Model), " ")+"   "+a.Root.State)
		for _, r := range list {
			task := ""
			if r.Task != "" {
				task = " · " + r.Task
			}
			indent := strings.Repeat("  ", r.Depth+1)
			out = append(out, fmt.Sprintf("%s└ %s %s%s  %s   %s", indent, r.Mark, r.Type, task, r.Model, r.Right))
			if details {
				for _, d := range r.Detail {
					out = append(out, indent+"    "+d)
				}
			}
		}
		if a.More != nil && !all {
			out = append(out, "  "+*a.More)
		}
	}
	cards := []*Card{v.Savings}
	if details {
		for i := range v.Details {
			cards = append(cards, &v.Details[i])
		}
	}
	for _, c := range cards {
		if c == nil {
			continue
		}
		out = append(out, c.Title)
		for _, r := range c.Rows {
			out = append(out, "  "+r.Label+"  "+r.Value)
		}
	}
	return append(out, v.Note+" · "+v.Updated)
}
