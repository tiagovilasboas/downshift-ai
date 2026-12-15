// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"bytes"
	"encoding/json"
	"sort"
	"time"
)

// Advisor counts the calls a harness's main model made to a stronger advisor
// model (Claude Code's /advisor) and the tokens they cost. The provider
// reports those calls apart from the message's own usage, so a reader of the
// top-level totals misses them: each call re-reads the conversation, uncached,
// at the advisor model's rate. Counts only.
type Advisor struct {
	Calls        int            `json:"calls"`
	InputTokens  int64          `json:"input_tokens"`
	OutputTokens int64          `json:"output_tokens"`
	CachedTokens int64          `json:"cached_tokens"`
	ByModel      []AdvisorModel `json:"by_model"`
}

// AdvisorModel is one advisor model's share.
type AdvisorModel struct {
	Model        string `json:"model"`
	Calls        int    `json:"calls"`
	InputTokens  int64  `json:"input_tokens"`
	OutputTokens int64  `json:"output_tokens"`
}

// advisorCall is one advisor sub-inference read from a transcript line.
type advisorCall struct {
	model              string
	input, out, cached int64
}

// advisorParser reads the advisor calls of one transcript line: the message
// id they belong to (lines of one response repeat its usage) and the calls.
type advisorParser func(line []byte) (at time.Time, id string, calls []advisorCall)

// advisorParsers names the harnesses whose transcripts record advisor calls.
// Codex has no advisor.
var advisorParsers = map[string]advisorParser{HarnessClaudeCode: parseClaudeAdvisor}

var advisorMark = []byte(`"advisor_message"`)

// parseClaudeAdvisor reads message.usage.iterations[] of an assistant line:
// an entry of type advisor_message is one advisor call, with its model.
func parseClaudeAdvisor(line []byte) (time.Time, string, []advisorCall) {
	if !bytes.Contains(line, advisorMark) {
		return time.Time{}, "", nil
	}
	var l struct {
		Type      string `json:"type"`
		Timestamp string `json:"timestamp"`
		Message   struct {
			ID    string `json:"id"`
			Usage struct {
				Iterations []struct {
					Type   string `json:"type"`
					Model  string `json:"model"`
					Input  int64  `json:"input_tokens"`
					Output int64  `json:"output_tokens"`
					Read   int64  `json:"cache_read_input_tokens"`
					Create int64  `json:"cache_creation_input_tokens"`
				} `json:"iterations"`
			} `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &l) != nil || l.Type != "assistant" || l.Message.ID == "" {
		return time.Time{}, "", nil
	}
	var calls []advisorCall
	for _, it := range l.Message.Usage.Iterations {
		if it.Type != "advisor_message" {
			continue
		}
		model := it.Model
		if model == "" {
			model = "unknown"
		}
		calls = append(calls, advisorCall{model: model, input: max(it.Input, 0), out: max(it.Output, 0), cached: max(it.Read, 0) + max(it.Create, 0)})
	}
	return parseTime(l.Timestamp), l.Message.ID, calls
}

// feedAdvisor counts the advisor calls of one line once per message id, inside
// the window. The ids are kept for the whole harness, so a session copied into
// another file (resume, fork) is not counted twice.
func (t *tally) feedAdvisor(line []byte, cutoff time.Time) {
	if t.advisor == nil {
		return
	}
	at, id, calls := t.advisor(line)
	if len(calls) == 0 || t.advisorSeen[id] || (!at.IsZero() && at.Before(cutoff)) {
		return
	}
	if len(t.advisorSeen) < maxAdvisorIDs {
		t.advisorSeen[id] = true
	}
	a := &t.stat.Advisor
	for _, c := range calls {
		a.Calls++
		a.InputTokens += c.input
		a.OutputTokens += c.out
		a.CachedTokens += c.cached
		a.add(AdvisorModel{Model: c.model, Calls: 1, InputTokens: c.input, OutputTokens: c.out})
	}
}

const maxAdvisorIDs = 1 << 20

func (a *Advisor) add(m AdvisorModel) {
	for i := range a.ByModel {
		if a.ByModel[i].Model == m.Model {
			a.ByModel[i].Calls += m.Calls
			a.ByModel[i].InputTokens += m.InputTokens
			a.ByModel[i].OutputTokens += m.OutputTokens
			return
		}
	}
	a.ByModel = append(a.ByModel, m)
}

func (a *Advisor) addAll(o Advisor) {
	a.Calls += o.Calls
	a.InputTokens += o.InputTokens
	a.OutputTokens += o.OutputTokens
	a.CachedTokens += o.CachedTokens
	for _, m := range o.ByModel {
		a.add(m)
	}
}

// finish orders the models by input tokens, then name, and never leaves the
// list null in JSON.
func (a *Advisor) finish() {
	if a.ByModel == nil {
		a.ByModel = []AdvisorModel{}
	}
	sort.Slice(a.ByModel, func(i, j int) bool {
		x, y := a.ByModel[i], a.ByModel[j]
		return x.InputTokens > y.InputTokens || x.InputTokens == y.InputTokens && x.Model < y.Model
	})
}
