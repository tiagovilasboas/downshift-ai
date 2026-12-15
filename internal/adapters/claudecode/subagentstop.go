// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/childend"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// maxTranscriptBytes bounds how much of a subagent transcript is read. The hook
// must stay cheap, and a transcript past this size is not worth pricing.
const maxTranscriptBytes = 32 << 20

// subagentUsage is what a finished subagent's transcript reports.
type subagentUsage struct {
	Model        string // model of the last assistant message
	Effort       string // reasoning effort of the last assistant line that names one
	Usage        telemetry.TokenUsage
	Advisor      []telemetry.AdvisorUsage // calls to an advisor model, outside Usage
	Verification string                   // outcome of the last recognised Bash verification check
}

// readSubagentUsage reads a Claude Code subagent transcript (JSONL). The API
// repeats one message id across several lines while streaming, with cumulative
// usage, so the last line per id is the one that counts. The model is what the
// API reported for the response, not what any hook asked for.
//
// Output is a lower bound: Claude Code writes a row per content block with the
// usage known at that moment, and a message whose final row (the one carrying
// stop_reason) is never written keeps a mid-stream output count. Measured
// 2026-11-16: 10 of 7,890 messages in 300 transcripts lacked that row. Input
// and cache counts are set when a message starts, so they are complete for
// every message the file holds.
func readSubagentUsage(path string) (subagentUsage, bool) {
	if filepath.Ext(path) != ".jsonl" {
		return subagentUsage{}, false
	}
	// Lstat first: opening a FIFO or device blocks until a writer appears.
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
		return subagentUsage{}, false
	}
	f, err := os.Open(path)
	if err != nil {
		return subagentUsage{}, false
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() || fi.Size() > maxTranscriptBytes {
		return subagentUsage{}, false
	}

	type usage struct {
		in, out, cached, cacheWrite int64
		advisor                     []telemetry.AdvisorUsage
	}
	byID := map[string]usage{}
	var order []string
	var model, effort string
	verify := newVerificationTracker()
	rd := bufio.NewReaderSize(io.LimitReader(f, maxTranscriptBytes), 1<<20)
	for {
		line, err := rd.ReadBytes('\n')
		if len(line) > 0 {
			var row struct {
				Type    string `json:"type"`
				Effort  string `json:"effort"`
				Message struct {
					ID      string          `json:"id"`
					Model   string          `json:"model"`
					Usage   map[string]any  `json:"usage"`
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &row) == nil {
				verify.observe(row.Message.Content)
				if row.Type == "assistant" && row.Message.ID != "" {
					u := telemetry.TokenUsageFromPayload(map[string]any{"usage": row.Message.Usage})
					if _, seen := byID[row.Message.ID]; !seen {
						order = append(order, row.Message.ID)
					}
					byID[row.Message.ID] = usage{u.InputTokens, u.OutputTokens, u.CachedTokens, u.CacheWriteTokens, telemetry.AdvisorFromUsage(row.Message.Usage)}
					if row.Message.Model != "" {
						model = row.Message.Model
					}
					if row.Effort != "" {
						effort = row.Effort
					}
				}
			}
		}
		if err != nil {
			break
		}
	}
	var total telemetry.TokenUsage
	var advisor []telemetry.AdvisorUsage
	for _, id := range order {
		u := byID[id]
		total.InputTokens += u.in
		total.OutputTokens += u.out
		total.CachedTokens += u.cached
		total.CacheWriteTokens += u.cacheWrite
		advisor = telemetry.AddAdvisor(advisor, u.advisor)
	}
	if total == (telemetry.TokenUsage{}) {
		return subagentUsage{}, false
	}
	return subagentUsage{
		Model:        model,
		Effort:       effort,
		Usage:        total,
		Advisor:      advisor,
		Verification: verify.outcome(),
	}, true
}

// firstAssistantModel reads a Claude Code subagent transcript (JSONL) and
// returns the model of its first assistant message: the model the child
// actually ran on, as its own transcript reports it. It is the same read the
// usage path makes (readSubagentUsage), bounded the same way, but it stops at
// the first assistant line so a child_ended observation can name the served
// model cheaply. "" when the path is not a readable transcript or names no
// model.
func firstAssistantModel(path string) string {
	if path == "" || filepath.Ext(path) != ".jsonl" {
		return ""
	}
	// Lstat first: opening a FIFO or device blocks until a writer appears.
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() || fi.Size() > maxTranscriptBytes {
		return ""
	}
	rd := bufio.NewReaderSize(io.LimitReader(f, maxTranscriptBytes), 1<<20)
	for {
		line, err := rd.ReadBytes('\n')
		if len(line) > 0 {
			var row struct {
				Type    string `json:"type"`
				Message struct {
					Model string `json:"model"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &row) == nil && row.Type == "assistant" && row.Message.Model != "" {
				return row.Message.Model
			}
		}
		if err != nil {
			return ""
		}
	}
}

// parseSubagentStop turns a SubagentStop payload into a ChildEnd: the agent id
// (hashed by the recorder) joins the usage to the "resolved" observation made at
// launch, and through it to the routing decision.
//
// Tokens come from, in order: (1) an inline `usage` object (the mod-router's
// turn.complete path, which already holds API counts and needs no transcript),
// or (2) the subagent's .jsonl transcript on disk (the settings SubagentStop
// path), re-read until it stops growing (readSettledSubagentUsage). Source stays SourceTranscript in both cases: a stop only prices usage
// and does not claim how the child ended. ok is false when there is no agent
// id or no usable tokens.
func parseSubagentStop(payload map[string]any) (hookport.ChildEnd, bool) {
	agent := stringFieldAny(payload, "agent_id", "agentId")
	if agent == "" {
		return hookport.ChildEnd{}, false
	}
	session := stringFieldAny(payload, "session_id", "sessionId")

	if inline := telemetry.TokenUsageFromPayload(payload); inline != (telemetry.TokenUsage{}) {
		usage := inline
		model := stringFieldAny(payload, "model", "model_id")
		effort := stopEffort(payload)
		verification := stringFieldAny(payload, "verification")
		if nested, ok := payload["usage"].(map[string]any); ok {
			if model == "" {
				model = stringFieldAny(nested, "model")
			}
			if effort == "" {
				effort = stringFieldAny(nested, "effort", "reasoning_effort")
			}
			if verification == "" {
				verification = stringFieldAny(nested, "verification")
			}
		}
		return hookport.ChildEnd{
			Harness:      harnessID,
			AgentKey:     agent,
			SessionID:    session,
			Model:        model,
			Usage:        &usage,
			Source:       hookport.SourceTranscript,
			IsChild:      true,
			Verification: verification,
			Effort:       effort,
		}, true
	}

	path := stringFieldAny(payload, "agent_transcript_path")
	if path == "" || !strings.HasSuffix(path, ".jsonl") {
		return hookport.ChildEnd{}, false
	}
	got, ok := readSettledSubagentUsage(path, transcriptSettle)
	// A child that ended on an API error or a cancel has no usage to price,
	// but its end is still recorded (status only, no usage).
	end := transcriptEnd(path)
	if !ok {
		if end == telemetry.ChildUnknown {
			return hookport.ChildEnd{}, false
		}
		return hookport.ChildEnd{
			Harness: harnessID, AgentKey: agent, SessionID: session,
			Source: hookport.SourceTranscript, IsChild: true, Status: end,
		}, true
	}
	usage := got.Usage
	effort := stopEffort(payload)
	if effort == "" {
		effort = got.Effort
	}
	return hookport.ChildEnd{
		Status:       end,
		Harness:      harnessID,
		AgentKey:     agent,
		SessionID:    session,
		Model:        got.Model,
		Usage:        &usage,
		Advisor:      got.Advisor,
		Cumulative:   true,
		Source:       hookport.SourceTranscript,
		IsChild:      true,
		Verification: got.Verification,
		Effort:       effort,
	}, true
}

// stopEffort is the child's effective effort as the SubagentStop payload
// reports it: `effort.level`, an object on Claude Code 2.1.328 (probe,
// docs/evidence/effort-hook-probe-2026-12-09.md), or a plain string.
func stopEffort(payload map[string]any) string {
	if obj, ok := payload["effort"].(map[string]any); ok {
		return stringFieldAny(obj, "level")
	}
	return stringFieldAny(payload, "effort", "reasoning_effort")
}

// HandleSubagentStop prices a finished subagent from its own transcript.
//
// The real spend is read here, once the subagent stops. A spawn the hook never
// rewrote has no launch observation: its usage is still recorded, unlinked,
// priced as unrouted. It is fail-open and idempotent (the shared recorder skips
// an agent already priced; SubagentStop can fire more than once). The returned
// note is for stderr.
func HandleSubagentStop(raw []byte, binaryVersion string, r core.Resolver) string {
	note, _ := handleSubagentStop(raw, binaryVersion, r)
	return note
}

// HandleSubagentStopOut is HandleSubagentStop that also returns the hook's
// stdout: a systemMessage with the child-end line when this call priced the
// subagent, the harness can show it and DOWNSHIFT_QUIET is not set. The line
// never changes what the subagent returned and never blocks.
func HandleSubagentStopOut(raw []byte, binaryVersion string, r core.Resolver) (any, string) {
	note, res := handleSubagentStop(raw, binaryVersion, r)
	if res.Usage == nil || res.Line == "" || !telemetry.ChildLineEnabled(core.ClaudeCodeCaps.CanShowChildLine) {
		return nil, note
	}
	return Output{SystemMessage: res.Line}, note
}

func handleSubagentStop(raw []byte, binaryVersion string, r core.Resolver) (string, childend.Result) {
	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil {
		return "", childend.Result{}
	}
	ce, ok := parseSubagentStop(payload)
	if !ok {
		return "", childend.Result{}
	}
	res := childend.Record(ce, binaryVersion, r)
	return res.Note, res
}
