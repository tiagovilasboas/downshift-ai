// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package telemetry

import "sort"

// AdvisorUsage is what one advisor model cost a child: the calls the child's
// own model made to a stronger advisor model (Claude Code's /advisor) and
// their tokens. The provider reports each call in usage.iterations[] (type
// advisor_message, with its model), outside the message's own totals, so the
// child's InputTokens and friends never include it. Each call re-reads the
// conversation at the advisor model's rate. Counts and the model id only.
type AdvisorUsage struct {
	Model        string `json:"model"`
	Calls        int64  `json:"calls"`
	InputTokens  int64  `json:"input_tokens,omitempty"`
	OutputTokens int64  `json:"output_tokens,omitempty"`
	// CachedTokens is cache-creation plus cache-read input, as for a child.
	CachedTokens int64 `json:"cached_tokens,omitempty"`
}

// AdvisorFromUsage reads the advisor calls from one decoded API usage object
// (the message.usage of a transcript line). It never fails: a missing or
// malformed iterations list yields nil, negative counts are clamped to zero.
func AdvisorFromUsage(usage map[string]any) []AdvisorUsage {
	its, _ := usage["iterations"].([]any)
	var out []AdvisorUsage
	for _, it := range its {
		m, ok := it.(map[string]any)
		if !ok || m["type"] != "advisor_message" {
			continue
		}
		model, _ := m["model"].(string)
		out = AddAdvisor(out, []AdvisorUsage{{
			Model:        ModelOrUnknown(model),
			Calls:        1,
			InputTokens:  numberToInt64(m["input_tokens"]),
			OutputTokens: numberToInt64(m["output_tokens"]),
			CachedTokens: numberToInt64(m["cache_read_input_tokens"]) + numberToInt64(m["cache_creation_input_tokens"]),
		}})
	}
	return out
}

// AddAdvisor sums b into a by model and returns the list ordered by model.
func AddAdvisor(a, b []AdvisorUsage) []AdvisorUsage {
	for _, u := range b {
		i := advisorIndex(a, u.Model)
		if i < 0 {
			a = append(a, AdvisorUsage{Model: u.Model})
			i = len(a) - 1
		}
		a[i].Calls += u.Calls
		a[i].InputTokens += u.InputTokens
		a[i].OutputTokens += u.OutputTokens
		a[i].CachedTokens += u.CachedTokens
	}
	sort.Slice(a, func(i, j int) bool { return a[i].Model < a[j].Model })
	return a
}

// AdvisorGrowth is total minus recorded, per model and field, never below
// zero: what a cumulative transcript's advisor calls gained since the last
// record. Models with no growth are left out; nil when nothing grew.
func AdvisorGrowth(total, recorded []AdvisorUsage) []AdvisorUsage {
	var out []AdvisorUsage
	for _, t := range total {
		var r AdvisorUsage
		if i := advisorIndex(recorded, t.Model); i >= 0 {
			r = recorded[i]
		}
		g := AdvisorUsage{
			Model:        t.Model,
			Calls:        max(0, t.Calls-r.Calls),
			InputTokens:  max(0, t.InputTokens-r.InputTokens),
			OutputTokens: max(0, t.OutputTokens-r.OutputTokens),
			CachedTokens: max(0, t.CachedTokens-r.CachedTokens),
		}
		if g != (AdvisorUsage{Model: t.Model}) {
			out = append(out, g)
		}
	}
	return out
}

// AdvisorTokens is the total of every token class across the advisor models.
func AdvisorTokens(us []AdvisorUsage) int64 {
	var n int64
	for _, u := range us {
		n += u.InputTokens + u.OutputTokens + u.CachedTokens
	}
	return n
}

func advisorIndex(us []AdvisorUsage, model string) int {
	for i := range us {
		if us[i].Model == model {
			return i
		}
	}
	return -1
}
