// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tools

import (
	"context"

	"github.com/tiagovilasboas/downshift-ai/internal/plan"
	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

// WorkerState is the worker setting the server resolved at start: the mode,
// the agents it can run, where the setting came from and any ignored values.
// The status tool reports it and plan builds its next steps from it.
type WorkerState struct {
	Mode   string   `json:"mode"`
	Agents []string `json:"agents,omitempty"`
	Source string   `json:"source,omitempty"`
	Notes  []string `json:"notes,omitempty"`
}

// Plan is the part of the state the planner reads.
func (w WorkerState) Plan() plan.Workers {
	return plan.Workers{Mode: w.Mode, Agents: append([]string(nil), w.Agents...)}
}

// CallCounts are the numbers a plan or delegate call records for adoption.
// They are counts only: no task text, directory or file name.
type CallCounts struct {
	Steps, DelegateSteps, SpawnSteps int
	Tasks, Write, GatewayRouted      int
}

// recordCall reports one plan or delegate call; code is a refusal code or "".
func (d Deps) recordCall(tool, code string, c CallCounts) {
	if d.OnCall != nil {
		d.OnCall(tool, code, c)
	}
}

// countedCuts names the tools whose cut is real external content (worker
// output) that never reached the model in full. The info envelopes (status,
// providers, ...) trim their own small JSON; that is never a saving, so a cut
// of any other tool is not reported.
var countedCuts = map[string]bool{"collect": true, "diff": true}

// reportCut reports one shortened result when it really got smaller and the
// tool cut external content. The client comes from ctx, as WithAdded reads it.
func (d Deps) reportCut(ctx context.Context, tool string, raw, emitted int) int {
	if d.Cut != nil && emitted < raw && countedCuts[tool] {
		d.Cut(tool, ClientFrom(ctx), raw, emitted)
		return emitted
	}
	return 0
}

// reportCollectCut reports the report cut of the deliveries a collect call
// hands out, one callback for the whole call.
func (d Deps) reportCollectCut(ctx context.Context, items []workers.Delivery) int {
	raw, emitted := 0, 0
	for _, dl := range items {
		if len(dl.Text) < dl.Raw {
			raw += dl.Raw
			emitted += len(dl.Text)
		}
	}
	return d.reportCut(ctx, "collect", raw, emitted)
}
