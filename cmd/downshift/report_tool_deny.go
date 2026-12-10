// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// toolDenySessions caps the logs the report reads for the tool-deny estimate.
const toolDenySessions = 300

// toolDenyEstimates prices, per harness that declares a tool deny switch and a
// readable log, the denied built-in tools its main sessions no longer loaded
// in the window. The logs are read only when the user or current-directory
// settings deny a bare tool name, so a machine with no deny pays nothing. Sizes come from sessions up to fixedContextDays back, so a
// tool denied inside a short window still has one. A harness with nothing to
// price is left out. Read only; paths stay in memory.
func toolDenyEstimates(home string, days int, now time.Time, calib tokencalib.Calibration) []accounting.ToolDenyEstimate {
	out := []accounting.ToolDenyEstimate{}
	if home == "" {
		return out
	}
	back := max(days, fixedContextDays)
	for _, h := range core.AllHarnessCaps() {
		read, ok := fixedContextReaders[h.Caps.ContextLogFormat]
		if !ok || h.Caps.ToolDenyKey == "" || !anyToolDenied(h.Caps, home) {
			continue
		}
		root := filepath.Join(home, filepath.FromSlash(h.Caps.ContextLogDir))
		got, _, truncated := fixedcontext.Collect(root, now.AddDate(0, 0, -back), toolDenySessions, now.Add(fixedContextBudget), read)
		est := accounting.EstimateToolDeny(accounting.ToolDenyInput{
			Harness: h.Harness, Sessions: got, Denied: sessionDenyList(h.Caps, home, got),
			Since: now.AddDate(0, 0, -days), Calibration: calib, Truncated: truncated || len(got) >= toolDenySessions,
		})
		if est.Turns > 0 {
			out = append(out, est)
		}
	}
	return out
}

// sessionDenyList reads, per session, the user deny list and the one of the
// directory the session ran in (cached per directory), for the built-in tool
// names the sessions loaded.
func sessionDenyList(caps core.HarnessCapabilities, home string, sessions []fixedcontext.Session) func(fixedcontext.Session) map[string]bool {
	seen := map[string]bool{}
	var names []string
	for _, s := range sessions {
		for _, t := range s.Tools {
			if !t.MCP && !seen[t.Name] {
				seen[t.Name] = true
				names = append(names, t.Name)
			}
		}
	}
	user := filepath.Join(home, filepath.FromSlash(caps.ToolDenyUserFile))
	cache := map[string]map[string]bool{}
	return func(s fixedcontext.Session) map[string]bool {
		if d, ok := cache[s.Dir]; ok {
			return d
		}
		files := []string{user}
		if s.Dir != "" {
			files = append(files, filepath.Join(s.Dir, filepath.FromSlash(caps.ToolDenyLocalFile)))
		}
		d := deniedIn(files, caps.ToolDenyKey, names)
		cache[s.Dir] = d
		return d
	}
}

// toolDenyText is the report line: an estimate, in cache reads, apart from
// every measured saving.
func toolDenyText(e accounting.ToolDenyEstimate) string {
	size := fmt.Sprintf("≈%s cache-read tokens", readout.ShortTokens(e.CacheReadTokens))
	if e.CacheReadTokens == 0 {
		size = fmt.Sprintf("%d characters of tool definitions (no calibrated ratio)", e.Chars)
	}
	line := fmt.Sprintf("%s: tool deny (estimated): %s avoided over %s, %s (%s). Cache reads, not billable tokens; not in the totals above (docs/evidence/tools-deny-study-2026-12-09.md)",
		e.Harness, size, plural(e.Turns, "turn"), plural(len(e.Tools), "tool"), strings.Join(e.Tools, ", "))
	if e.Truncated {
		line += "; not every log was read, a lower bound"
	}
	return line
}

// anyToolDenied says whether the user or current-directory settings deny at
// least one bare tool name (an entry without a rule in parentheses).
func anyToolDenied(caps core.HarnessCapabilities, home string) bool {
	files := []string{filepath.Join(home, filepath.FromSlash(caps.ToolDenyUserFile))}
	if wd, err := os.Getwd(); err == nil {
		files = append(files, filepath.Join(wd, filepath.FromSlash(caps.ToolDenyLocalFile)))
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var v any
		if json.Unmarshal(b, &v) != nil {
			continue
		}
		for _, k := range strings.Split(caps.ToolDenyKey, ".") {
			m, _ := v.(map[string]any)
			v = m[k]
		}
		list, _ := v.([]any)
		for _, e := range list {
			if s, ok := e.(string); ok && s != "" && !strings.Contains(s, "(") {
				return true
			}
		}
	}
	return false
}
