// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// ToolHabits counts how the agent fetched text, from the exec log: files read
// through the shell or the harness's own read tool, and `gh --json` results
// printed whole or filtered first. Counts and bytes shown, never a command.
type ToolHabits struct {
	ShellReads     int   `json:"shell_reads"`
	ShellReadBytes int64 `json:"shell_read_bytes"`
	ToolReads      int   `json:"tool_reads"`
	ToolReadBytes  int64 `json:"tool_read_bytes"`
	GhJSONRaw      int   `json:"gh_json_raw"`
	GhJSONRawBytes int64 `json:"gh_json_raw_bytes"`
	GhJSONFiltered int   `json:"gh_json_filtered"`
}

// BuildToolHabits tallies the rows a harness delivered in the window of scope.
// Reads count only for a harness whose read tool is logged in that window: on
// any other, every read would look like a shell read. Direct runs are left out,
// as in the headline.
func BuildToolHabits(evs []execwrap.Event, scope Scope, now time.Time) ToolHabits {
	rows := ScopeExec(evs, scope, now)
	logsReads := map[string]bool{}
	for _, ev := range rows {
		if ev.Family == execwrap.FamilyReadTool {
			logsReads[ev.Harness] = true
		}
	}
	var h ToolHabits
	for _, ev := range rows {
		if ev.Entry != execwrap.EntryHook && ev.Entry != execwrap.EntryPostToolUse {
			continue
		}
		switch {
		case ev.GhJSON == execwrap.GhJSONRaw:
			h.GhJSONRaw++
			h.GhJSONRawBytes += ev.EmittedBytes
		case ev.GhJSON == execwrap.GhJSONFiltered:
			h.GhJSONFiltered++
		case !logsReads[ev.Harness]:
		case ev.Family == execwrap.FamilyReadTool:
			h.ToolReads++
			h.ToolReadBytes += ev.EmittedBytes
		case ev.ShellFileRead():
			h.ShellReads++
			h.ShellReadBytes += ev.EmittedBytes
		}
	}
	return h
}

// ToolHabitsLine words h for `downshift stats`; "" when there is nothing to say.
func ToolHabitsLine(h ToolHabits) string {
	line := ""
	if n := h.ShellReads + h.ToolReads; n > 0 {
		line = fmt.Sprintf("File reads: %d of %d through the shell (%d%%, %s) · read tool %d (%s)",
			h.ShellReads, n, h.ShellReads*100/n, FormatBytes(h.ShellReadBytes), h.ToolReads, FormatBytes(h.ToolReadBytes))
	}
	if n := h.GhJSONRaw + h.GhJSONFiltered; n > 0 {
		if line != "" {
			line += " · "
		}
		line += fmt.Sprintf("gh --json without a filter: %d of %d (%s)", h.GhJSONRaw, n, FormatBytes(h.GhJSONRawBytes))
	}
	return line
}
