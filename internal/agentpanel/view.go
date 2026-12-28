// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"fmt"
	"time"
)

// View is the whole band and pane as data: the terminal and the tab of
// the harness's app only draw it.
type View struct {
	Lang       string            `json:"lang"`
	Session    string            `json:"session"`
	Status     string            `json:"status"` // live, unavailable
	Pill       string            `json:"pill"`
	Notice     *string           `json:"notice"`
	Band       []Segment         `json:"band"`
	BandText   string            `json:"band_text"`
	MenuText   string            `json:"menu_text"`
	Tasks      TasksCard         `json:"tasks"`
	Agents     AgentsCard        `json:"agents"`
	Savings    *Card             `json:"savings"`
	Efficiency *Card             `json:"efficiency"`
	Tiles      []Tile            `json:"tiles"`
	Details    []Card            `json:"details"`
	Buttons    map[string]string `json:"buttons"`
	Note       string            `json:"note"`
	Updated    string            `json:"updated"`
	Offline    Offline           `json:"offline"`
	Spawned    int               `json:"spawned"`
	State      *PaneState        `json:"state,omitempty"`
}

// Offline is what a view that stays on screen shows once its refresh failed.
type Offline struct {
	Pill string `json:"pill"`
	Note string `json:"note"`
}

// TasksCard is tasks-section.tsx / desktop tasks.tsx.
type TasksCard struct {
	Title    string     `json:"title"`
	Summary  string     `json:"summary"`
	Percent  *int       `json:"percent"`
	Source   *string    `json:"source"`
	Now      *string    `json:"now"`
	NowLabel string     `json:"now_label"`
	Alerts   []string   `json:"alerts"`
	Items    []TaskLine `json:"items"`
}

// TaskLine is one task with its status mark.
type TaskLine struct {
	Mark  string `json:"mark"`
	Color string `json:"color"`
	Label string `json:"label"`
}

// AgentsCard is agents-section.tsx: the orchestrator as root, the agents under it.
type AgentsCard struct {
	Title   string      `json:"title"`
	Summary string      `json:"summary"`
	Empty   string      `json:"empty"`
	Root    RootLine    `json:"root"`
	Rows    []AgentLine `json:"rows"`
	All     []AgentLine `json:"all"`
	More    *string     `json:"more"`
	Counts  CountsJSON  `json:"counts"`
}

// RootLine is the orchestrator row.
type RootLine struct {
	Label  string `json:"label"`
	Model  string `json:"model"`
	State  string `json:"state"`
	Active bool   `json:"active"`
}

// AgentLine is one agent row.
type AgentLine struct {
	Mark   string   `json:"mark"`
	Color  string   `json:"color"`
	Type   string   `json:"type"`
	Task   string   `json:"task"`
	Model  string   `json:"model"`
	Effort string   `json:"effort"`
	Right  string   `json:"right"`
	Depth  int      `json:"depth"`
	Detail []string `json:"detail"`
	// PeakContext is the agent's largest one-turn context in tokens, absent
	// when not measured; OverContext is set when it passed the threshold.
	PeakContext int64 `json:"peak_context,omitempty"`
	OverContext bool  `json:"over_context,omitempty"`
}

// CountsJSON is Counts with the app's keys.
type CountsJSON struct {
	Total  int `json:"total"`
	Active int `json:"active"`
	Failed int `json:"failed"`
	Stale  int `json:"stale"`
}

// Input is everything a view is built from.
type Input struct {
	Harness string    // whose figures the pane shows, e.g. "codex"
	Session string    // the session hash shown in the pane
	Snap    *Snapshot // nil when Downshift could not be read
	Reason  string    // why it could not, in the speaker's language
	Roster  Roster
	Now     time.Time
	Lang    string
	Columns int    // the terminal width the band is fitted to
	Notice  string // shown instead of the release notice when set
	// ContextThreshold flags an agent whose peak context passed it, in
	// tokens; 0 flags none. The caller decides it (a heuristic, not a limit).
	ContextThreshold int64
	WithState        bool // add View.State, for a page that runs the pane
}

// Build decides everything the band and pane show.
func Build(in Input) View {
	sp := Speaker{Lang: in.Lang}
	agents := Sweep(in.Roster.Agents, in.Now)
	tasks := in.Roster.Tasks
	in.Roster.Tasks = SweepTasks(tasks, in.Now)
	c := countOf(agents)
	shown, hidden := rows(agents)
	busy := in.Roster.RootBusy || c.Active > 0 || progressOf(in.Roster.Tasks).Running > 0
	status, pill := "live", sp.T("pill.live")
	var notice *string
	if in.Snap == nil {
		status, pill = "unavailable", sp.T("pill.na")
		n := sp.T("note.unavailable", "reason", in.Reason)
		notice = &n
	} else if in.Notice != "" {
		notice = &in.Notice
	} else if in.Snap.UpdateAvailable && in.Snap.Latest != "" {
		n := sp.T("pane.update", "to", in.Snap.Latest)
		notice = &n
	}
	segs := Band(sp, in.Snap, in.Roster.Tasks, agents)
	savings := Savings(sp, in.Snap, in.Harness)
	at := in.Now.Local().Format("15:04:05")
	v := View{
		Lang: sp.Lang, Session: in.Session, Status: status, Pill: pill, Notice: notice,
		Band: segs, BandText: Line(Fitted(segs, max(in.Columns, 40))), MenuText: Line(Fitted(segs, 96)),
		Tasks:      tasksCard(sp, in.Roster.Tasks),
		Agents:     agentsCard(sp, in, agents, shown, hidden, c, busy),
		Savings:    savings,
		Efficiency: Efficiency(sp, savings),
		Tiles:      Tiles(sp, in.Snap, c, savings),
		Details:    []Card{},
		Buttons:    map[string]string{},
		Note:       sp.T("note.estimate"),
		Updated:    sp.T("note.updated", "time", at),
		Offline:    Offline{Pill: sp.T("pill.waiting"), Note: sp.T("note.offline", "time", at)},
		Spawned:    c.Total,
	}
	if card := Compactor(sp, in.Snap, in.Harness); card != nil {
		v.Details = append(v.Details, *card)
	}
	if in.WithState {
		v.State = paneState(in, settle(in.Roster.Agents, in.Now), tasks)
	}
	for _, k := range []string{"refresh", "all", "active", "details", "less", "hideBand", "showBand"} {
		v.Buttons[k] = sp.T("button." + k)
	}
	return v
}

func tasksCard(sp Speaker, tasks []Task) TasksCard {
	p := progressOf(tasks)
	card := TasksCard{Title: sp.T("tasks.title"), Summary: sp.T("tasks.none"), Percent: p.Percent,
		NowLabel: sp.T("tasks.now"), Alerts: []string{}, Items: []TaskLine{}}
	if p.Total > 0 {
		card.Summary = sp.T("tasks.doneOf", "done", p.Completed, "total", p.Total)
		src := sp.T("tasks.fromPlan")
		card.Source = &src
	}
	if p.Blocked > 0 {
		card.Alerts = append(card.Alerts, sp.TN("tasks.blocked", p.Blocked))
	}
	if p.Stale > 0 {
		card.Alerts = append(card.Alerts, sp.TN("tasks.stale", p.Stale))
	}
	for _, t := range tasks {
		label := Clean(t.Label, 80)
		if t.Status == Running && card.Now == nil {
			card.Now = &label
		}
		l := LookOf(t.Status)
		card.Items = append(card.Items, TaskLine{l.Mark, l.Color, label})
	}
	return card
}

func agentsCard(sp Speaker, in Input, agents, shown []Agent, hidden int, c Counts, busy bool) AgentsCard {
	card := AgentsCard{
		Title:   sp.T("agents.title"),
		Summary: sp.TN("agents.active", c.Active) + " · " + sp.T("agents.total", "n", c.Total),
		Empty:   sp.T("agents.noneRunning"),
		Root:    RootLine{Label: sp.T("agents.orchestrator"), State: sp.T("report.idle"), Active: busy},
		Rows:    lines(sp, shown, in.Now, in.ContextThreshold),
		All:     lines(sp, agents, in.Now, in.ContextThreshold),
		Counts:  CountsJSON(c),
	}
	if c.Total == 0 {
		card.Empty = sp.T("agents.noneYet")
	}
	if in.Roster.RootModel != "" {
		card.Root.Model = Clean(sp.ModelName(in.Roster.RootModel), 60)
	}
	if busy {
		card.Root.State = sp.T("status.running")
	}
	if hidden > 0 {
		more := sp.T("agents.more", "n", hidden)
		card.More = &more
	}
	return card
}

func lines(sp Speaker, agents []Agent, now time.Time, threshold int64) []AgentLine {
	out := make([]AgentLine, 0, len(agents))
	for _, a := range agents {
		l := LookOf(a.Status)
		start, end := a.Started, a.Ended
		if start.IsZero() {
			start = now
		}
		if a.Status == Running || a.Status == Stale {
			end = now
		} else if end.IsZero() || end.After(now) {
			end = start
		}
		model := Clean(sp.ModelName(a.Model), 60)
		role := Clean(a.Role, 60)
		if role == "" {
			role = "agent"
		}
		line := AgentLine{
			Mark: l.Mark, Color: l.Color, Type: role, Task: Clean(a.Task, 80), Model: model,
			Effort: Clean(a.Effort, 20), Depth: min(max(a.Depth, 1), 4),
			Right: fmt.Sprintf("%s · %s", sp.T("status."+a.Status), Elapsed(end.Sub(start))),
			// The rollout names the model that ran, never the one asked for.
			Detail: []string{sp.T("detail.effective", "effective", model)},
		}
		withContext(sp, &line, a.PeakContext, threshold)
		out = append(out, line)
	}
	return out
}

// withContext adds the peak context to a row: "ctx 212.4k" after the time,
// "ctx 212.4k!" past the threshold. An unmeasured peak (0) adds nothing.
func withContext(sp Speaker, line *AgentLine, peak, threshold int64) {
	if peak <= 0 {
		return
	}
	line.PeakContext = peak
	line.OverContext = threshold > 0 && peak > threshold
	line.Right += " · ctx " + sp.Tokens(peak)
	if line.OverContext {
		line.Right += "!"
	}
}
