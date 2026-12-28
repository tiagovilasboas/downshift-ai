// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package agentpanel builds the band and the dashboard pane outside a mod (a
// terminal or an app tab): the same figures, rules and copy as the
// Claude Code mod in mods/downshift-agents, ported rule by rule. An adapter
// fills a Roster from its own logs; this package decides what is shown.
//
// Downshift by Tiago Vilas Boas
// https://github.com/tiagovilasboas/downshift-ai
package agentpanel

import "time"

// Agent statuses, the mod's vocabulary (shared/ui/status.ts).
const (
	Running   = "running"
	Stale     = "stale"
	Completed = "completed"
	Failed    = "failed"
	Blocked   = "blocked"
	Cancelled = "cancelled"
	Pending   = "pending"
)

// Agent is one subagent of the conversation as the harness logged it.
// Times are zero when not observed.
type Agent struct {
	ID, Parent string
	Role, Task string // Task: the short name the orchestrator gave the spawn
	Model      string
	Effort     string
	Status     string
	Depth      int // 1 for a child of the orchestrator
	Started    time.Time
	Ended      time.Time
	Touched    time.Time // the last write to the agent's log
	Tools      int       // tool calls its log shows; 0 when the harness has none
	// PeakContext is the largest context one turn sent (input plus cached
	// tokens), as the harness logged it; 0 means not measured, never a zero.
	PeakContext int64
	// ToolUseKey joins the spawn to its telemetry (readout.ToolUseKey)
	// and RequestedModel is what the spawn asked for; "" when not logged.
	ToolUseKey, RequestedModel string
	live                       bool
}

// Task is one step of the conversation's task list (Codex: update_plan).
type Task struct {
	Label, Status string
	Touched       time.Time // last change of its status or label; zero when unknown
}

// Roster is what an adapter reads for one conversation.
type Roster struct {
	Conversation string
	RootModel    string
	RootEffort   string
	Agents       []Agent
	Tasks        []Task
	// RootBusy: the conversation itself is in a turn, with or without agents.
	RootBusy bool
}

// Snapshot is the part of `downshift session --panel` the band and pane use.
// A nil *Snapshot means Downshift could not be read.
type Snapshot struct {
	Raw             []byte `json:"-"` // the JSON it was read from
	Version         string `json:"version"`
	Latest          string `json:"latest"`
	UpdateAvailable bool   `json:"update_available"`
	// WeeklyUsed is the weekly limit used percentage per harness.
	WeeklyUsed map[string]float64 `json:"weekly_used_percent"`
	Compactor  *struct {
		Commands  int64 `json:"commands"`
		Compacted int64 `json:"compacted"`
		Tokens    int64 `json:"estimated_tokens_saved"`
		ByModel   []struct {
			Harness string `json:"harness"`
			Model   string `json:"model"`
			Tokens  int64  `json:"tokens"`
			Ratio   struct {
				BytesPerToken float64 `json:"bytes_per_token"`
			} `json:"token_ratio"`
		} `json:"by_model"`
	} `json:"compactor"`
	BelowSession []struct {
		Harness       string `json:"harness"`
		Observed      bool   `json:"observed"`
		Billable      int64  `json:"billable"`
		BelowBillable int64  `json:"below_billable"`
		Quota         *struct {
			Session float64 `json:"session"`
			Ran     float64 `json:"ran"`
		} `json:"quota_estimate"`
	} `json:"below_session_by_harness"`
	Efficiency struct {
		Harnesses []struct {
			Harness     string  `json:"harness"`
			Ended       int     `json:"ended"`
			Reworked    int     `json:"reworked"`
			ReworkRatio float64 `json:"rework_ratio"`
		} `json:"harnesses"`
	} `json:"efficiency"`
}
