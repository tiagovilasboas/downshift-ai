// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"encoding/json"
	"strconv"
	"time"
)

// PaneState is what the Claude Code pane itself draws from (types/index.d.ts
// of the mod), for a page that runs the pane's code. It carries facts only:
// the mod computes the rows, figures and copy.
type PaneState struct {
	Now    int64       `json:"now"` // ms, the clock of this frame
	Agents []PaneAgent `json:"agents"`
	Board  PaneBoard   `json:"board"`
	// Panel is the `downshift session --panel` JSON cut to the keys the mod's
	// parsePanel reads; absent when Downshift could not be read.
	Panel json.RawMessage `json:"panel,omitempty"`
	// Harness names whose rows the pane's one-harness figures read.
	Harness string `json:"harness"`
	// RootBusy lights the orchestrator while the main session works alone.
	RootBusy bool `json:"rootBusy"`
}

// PaneAgent is the mod's Agent. Times are in ms.
type PaneAgent struct {
	ID             string `json:"id"`
	ToolUseKey     string `json:"toolUseKey,omitempty"`
	Label          string `json:"label"`
	Type           string `json:"type"`
	ParentID       string `json:"parentId,omitempty"`
	RequestedModel string `json:"requestedModel,omitempty"`
	ParentModel    string `json:"parentModel,omitempty"`
	EffectiveModel string `json:"effectiveModel,omitempty"`
	Status         string `json:"status"`
	StartedAt      int64  `json:"startedAt"`
	TouchedAt      int64  `json:"touchedAt,omitempty"`
	EndedAt        int64  `json:"endedAt,omitempty"`
	Runs           int    `json:"runs"`
	Tools          int    `json:"tools"`
	// PeakContext is the peak the harness's own log shows, for a spawn
	// Downshift's telemetry has none for.
	PeakContext int64    `json:"peakContext,omitempty"`
	SeenTurns   []string `json:"seenTurns"`
}

// PaneBoard is the mod's TaskBoard.
type PaneBoard struct {
	Source string     `json:"source"`
	Tasks  []PaneTask `json:"tasks"`
}

// PaneTask is the mod's Task.
type PaneTask struct {
	ID        string   `json:"id"`
	Subject   string   `json:"subject"`
	Status    string   `json:"status"`
	BlockedBy []string `json:"blockedBy"`
	TouchedAt int64    `json:"touchedAt,omitempty"`
}

// paneKeys are the panel fields the mod's parsePanel reads.
var paneKeys = []string{
	"switched", "model_switched", "effort_changed", "held", "observed", "tokens", "tokens_line", "spawns", "routing_why",
	"compactor", "tokens_saved_scope", "below_session_by_harness", "efficiency", "skills", "adoption_line",
	"version", "latest", "update_available", "context_peak_threshold", "weekly_used_percent",
}

// paneState builds the state from swept agents. A changed binary clears the
// release fields, as Snap does.
func paneState(in Input, agents []Agent, tasks []Task) *PaneState {
	s := &PaneState{RootBusy: in.Roster.RootBusy, Now: in.Now.UnixMilli(), Harness: in.Harness, Agents: []PaneAgent{}, Board: PaneBoard{Source: "none", Tasks: []PaneTask{}}}
	listed := map[string]bool{}
	for _, a := range agents {
		listed[a.ID] = true
	}
	for _, a := range agents {
		s.Agents = append(s.Agents, paneAgent(a, listed, in.Roster.RootModel, in.Now))
	}
	for i, t := range tasks[:min(len(tasks), MaxTasks)] {
		s.Board.Source = "plan"
		task := PaneTask{ID: strconv.Itoa(i), Subject: Clean(t.Label, 80), Status: t.Status, BlockedBy: []string{}}
		if !t.Touched.IsZero() {
			task.TouchedAt = t.Touched.UnixMilli()
		}
		s.Board.Tasks = append(s.Board.Tasks, task)
	}
	var full map[string]json.RawMessage
	if in.Snap != nil && json.Unmarshal(in.Snap.Raw, &full) == nil {
		kept := map[string]json.RawMessage{}
		for _, k := range paneKeys {
			if v, ok := full[k]; ok {
				kept[k] = v
			}
		}
		if !in.Snap.UpdateAvailable {
			delete(kept, "latest")
			delete(kept, "update_available")
		}
		s.Panel, _ = json.Marshal(kept)
	}
	return s
}

func paneAgent(a Agent, listed map[string]bool, rootModel string, now time.Time) PaneAgent {
	start, end := a.Started, a.Ended
	if start.IsZero() {
		start = now
	}
	out := PaneAgent{
		ID: a.ID, ToolUseKey: a.ToolUseKey, Label: Clean(a.Task, 80), Type: Clean(a.Role, 60),
		RequestedModel: Clean(a.RequestedModel, 60), ParentModel: Clean(rootModel, 60),
		Status: a.Status, StartedAt: start.UnixMilli(), Runs: 1, Tools: a.Tools, PeakContext: a.PeakContext, SeenTurns: []string{},
	}
	if out.Type == "" {
		out.Type = "agent"
	}
	if a.Model != "unknown" {
		out.EffectiveModel = Clean(a.Model, 60)
	}
	if listed[a.Parent] {
		out.ParentID = a.Parent
	}
	if !a.Touched.IsZero() {
		out.TouchedAt = a.Touched.UnixMilli()
	}
	if a.Status != Running && a.Status != Stale {
		if end.IsZero() || end.After(now) {
			end = start
		}
		out.EndedAt = end.UnixMilli()
	}
	return out
}
