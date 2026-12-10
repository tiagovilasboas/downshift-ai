// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

// Doctor lists built-in tools that were loaded but never called over the last
// unusedToolsDays days. Main and subagent logs both count: a deny applies to
// subagents too. Information only until the acceptance study passes.
const (
	unusedToolsLimit       = 100
	unusedToolsMinSessions = 10
)

// checkUnusedTools adds one row per harness that declares a tool deny switch
// (HarnessCapabilities.ToolDenyKey) and a readable log. It never warns.
func checkUnusedTools(rep *doctorReport, env doctorEnv) {
	if env.Home == "" {
		return
	}
	for _, h := range core.AllHarnessCaps() {
		read, ok := fixedContextReaders[h.Caps.ContextLogFormat]
		if !ok || h.Caps.ToolDenyKey == "" {
			continue
		}
		root := filepath.Join(env.Home, filepath.FromSlash(h.Caps.ContextLogDir))
		rep.add(unusedToolsRow(h.Harness, root, h.Caps.ToolDenyProtected, read))
	}
}

func unusedToolsRow(harness, root string, protected []string, read func(string) (fixedcontext.Session, bool)) doctorCheck {
	now := time.Now()
	got, _, _ := fixedcontext.Collect(root, now.AddDate(0, 0, -fixedContextDays), unusedToolsLimit, now.Add(fixedContextBudget), read)
	row := doctorCheck{ID: "unused-tools", Harness: harness, Status: doctorOK}
	withTools := 0
	var main []fixedcontext.Session
	for _, s := range got {
		if len(s.Tools) > 0 {
			withTools++
		}
		if !s.Subagent {
			main = append(main, s)
		}
	}
	cands := fixedcontext.Unused(got, protected, unusedToolsMinSessions)
	switch {
	case withTools < unusedToolsMinSessions:
		row.Detail = fmt.Sprintf("%s with tool definitions in the last %d days, fewer than %d; no tool is judged unused",
			plural(withTools, "session"), fixedContextDays, unusedToolsMinSessions)
	case len(cands) == 0:
		row.Detail = fmt.Sprintf("every loaded built-in tool was called in %d sessions (%d days)", withTools, fixedContextDays)
	default:
		row.Detail = unusedToolsText(cands, withTools, fixedcontext.Summarize(main).CharsPerToken)
	}
	return row
}

func unusedToolsText(cands []fixedcontext.Candidate, sessions int, charsPerToken float64) string {
	total := 0
	names := make([]string, len(cands))
	for i, c := range cands {
		total += c.Chars
		names[i] = c.Name
	}
	size := fmt.Sprintf("%d characters", total)
	if charsPerToken > 0 {
		size = fmt.Sprintf("≈%.1fk tokens", float64(total)/charsPerToken/1000)
	}
	return fmt.Sprintf("%d built-in tools loaded but never called in %d sessions (%d days): %s per turn. %s",
		len(cands), sessions, fixedContextDays, size, strings.Join(names, ", "))
}
