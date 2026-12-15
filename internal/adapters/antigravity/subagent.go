// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookpayload"
)

func isSubagentTool(name string) bool {
	return name == "invoke_subagent" || name == "spawn_agent"
}

func promptOf(m map[string]any) string {
	return hookpayload.TaskText(m, "Prompt", "prompt", "task", "Task")
}

// decidedSubagent returns the child a routing row is about: the last subagent
// that has a Prompt, the same one Handle ends up returning a decision for.
func decidedSubagent(ti map[string]any) map[string]any {
	subagents, _ := ti["Subagents"].([]any)
	var decided map[string]any
	for _, raw := range subagents {
		if subagent, ok := raw.(map[string]any); ok && promptOf(subagent) != "" {
			decided = subagent
		}
	}
	return decided
}

// targetSubagent returns the single subagent map that metadata methods
// (TaskText, RequestedModel, AgentTypeIdentifier) describe.
func targetSubagent(toolName string, ti map[string]any) map[string]any {
	if !isSubagentTool(toolName) {
		return nil
	}
	if sub := decidedSubagent(ti); sub != nil {
		return sub
	}
	if raw, ok := ti["Subagents"]; ok && raw != nil {
		return nil
	}
	if isSubagentTool(toolName) && promptOf(ti) != "" {
		return ti
	}
	return nil
}

// subagentTargets extracts the mutable subagent argument maps to route:
// Subagents[] when present and non-empty, or top-level args for a flat spawn.
func subagentTargets(toolName string, ti map[string]any) []map[string]any {
	if !isSubagentTool(toolName) {
		return nil
	}
	if raw, ok := ti["Subagents"]; ok && raw != nil {
		list, isSlice := raw.([]any)
		if !isSlice || len(list) == 0 {
			return nil
		}
		out := make([]map[string]any, 0, len(list))
		for _, item := range list {
			if sub, ok := item.(map[string]any); ok {
				out = append(out, sub)
			}
		}
		return out
	}
	if isSubagentTool(toolName) && promptOf(ti) != "" {
		return []map[string]any{ti}
	}
	return nil
}

func rawModelOf(m map[string]any) string {
	if v := strings.TrimSpace(hookpayload.StringField(m, "Model")); v != "" {
		return v
	}
	return strings.TrimSpace(hookpayload.StringField(m, "model"))
}

func resolveRequestedModel(m map[string]any, parentModel string) string {
	raw := rawModelOf(m)
	if raw == "" || raw == "inherit" {
		if parent := strings.TrimSpace(parentModel); parent != "" {
			return parent
		}
	}
	return raw
}

func modelWriteKey(m map[string]any) string {
	if _, ok := m["Model"]; ok {
		return "Model"
	}
	if _, ok := m["model"]; ok {
		return "model"
	}
	return "Model"
}

func routeSubagent(ev Event, m map[string]any, session core.SessionList, res core.Resolver) (core.Decision, bool, bool) {
	prompt := promptOf(m)
	if prompt == "" {
		return core.Decision{}, false, false
	}

	rawModel := rawModelOf(m)
	fromParent := rawModel == "" || rawModel == "inherit"
	currentModel := rawModel
	if fromParent {
		currentModel = strings.TrimSpace(ev.ModelName)
	}
	agentType := hookpayload.TaskText(m, "TypeName", "typeName", "subagent_type")
	decision := core.RouteSpawn(core.Request{
		Prompt:         prompt,
		Harness:        harnessID,
		AgentType:      agentType,
		ModelInherited: fromParent,
		CurrentModelID: currentModel,
	}, res)
	decision.Baseline.RequestedID = currentModel

	plan := decision.PlanSession(core.AntigravityCaps, res, session, currentModel)
	if plan.HoldForeign || plan.PreserveExplicit || !plan.RewriteModel || !session.Contains(plan.Model.ID) {
		return decision, false, true
	}
	if len(decision.Corrections) > 0 {
		return decision, false, true
	}
	if !core.CanWriteSessionID(harnessID, plan.Model.ID, plan.Session, res) {
		return decision, false, true
	}

	m[modelWriteKey(m)] = plan.WriteName
	decision.Model = plan.Model
	return decision, true, true
}
