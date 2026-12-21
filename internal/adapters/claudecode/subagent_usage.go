// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// subagentUsage is what a finished subagent's transcript reports.
type subagentUsage struct {
	Model        string // model of the last assistant message
	Effort       string // reasoning effort of the last assistant line that names one
	Usage        telemetry.TokenUsage
	Advisor      []telemetry.AdvisorUsage // calls to an advisor model, outside Usage
	Verification string                   // outcome of the last recognised Bash verification check
	// PeakContext is the largest context one assistant message read: input +
	// cache read + cache write of its last line. Output is not context.
	PeakContext int64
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
// every message the file holds, so the per-message peak context is exact.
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
	var peak int64
	for _, id := range order {
		u := byID[id]
		// cached already holds cache read + cache write (TokenUsageFromPayload).
		peak = max(peak, u.in+u.cached)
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
		PeakContext:  peak,
	}, true
}
