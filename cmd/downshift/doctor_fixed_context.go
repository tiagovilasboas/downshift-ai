// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

// Doctor reads the newest sessions of each harness whose log it can parse,
// within a small window and time budget, so the row stays cheap.
const (
	fixedContextSessions = 20
	fixedContextDays     = 30
)

var fixedContextBudget = 3 * time.Second

// fixedContextReaders maps HarnessCapabilities.ContextLogFormat to its reader.
// Shared code switches on the format, never on a harness name.
var fixedContextReaders = map[string]func(string) (fixedcontext.Session, bool){
	"claude-jsonl": claudecode.ReadFixedContext,
}

// fmtK prints a token count: below 1000 as is, else rounded to thousands.
func fmtK(n int64) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%dK", (n+500)/1000)
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// checkFixedContext adds one information-only row per harness: how many tokens
// of system prompt and tool definitions it resends every turn, measured from
// the harness's own session log. It never warns and never fails.
func checkFixedContext(rep *doctorReport, env doctorEnv) {
	for _, h := range core.AllHarnessCaps() {
		if env.Harness == "" && isSkippedHarness(rep, h.Harness) {
			continue
		}
		read, ok := fixedContextReaders[h.Caps.ContextLogFormat]
		if !ok || env.Home == "" {
			if env.Verbose {
				rep.add(doctorCheck{ID: "fixed context", Harness: h.Harness, Status: doctorOK,
					Detail: "not available: no readable session log (docs/reference/harness-matrix.md)"})
			}
			continue
		}
		rep.add(fixedContextRow(h.Harness, filepath.Join(env.Home, filepath.FromSlash(h.Caps.ContextLogDir)), read))
	}
}

func fixedContextRow(harness, root string, read func(string) (fixedcontext.Session, bool)) doctorCheck {
	now := time.Now()
	mainOnly := func(path string) (fixedcontext.Session, bool) {
		s, ok := read(path)
		return s, ok && !s.Subagent
	}
	got, _, truncated := fixedcontext.Collect(root, now.AddDate(0, 0, -fixedContextDays), fixedContextSessions, now.Add(fixedContextBudget), mainOnly)
	row := doctorCheck{ID: "fixed context", Harness: harness, Status: doctorOK}
	sum := fixedcontext.Summarize(got)
	switch {
	case sum.Sessions == 0:
		row.Detail = fmt.Sprintf("no session in the last %d days", fixedContextDays)
	case sum.Logged == 0:
		row.Detail = fmt.Sprintf("%s in %d days, none logs its system prompt or tool definitions; nothing to measure",
			plural(sum.Sessions, "session"), fixedContextDays)
	default:
		row.Detail = fixedContextText(sum, truncated)
	}
	return row
}

func fixedContextText(sum fixedcontext.Summary, truncated bool) string {
	k, total, unit := sum.ByKind, sum.PerTurnTokens, "tokens"
	if sum.Calibrated == 0 {
		k, total, unit = sum.ByKindChars, sum.PerTurnChars, "characters"
	}
	parts := fmt.Sprintf("system %s, built-in tools %s, MCP tools %s", fmtK(k[fixedcontext.KindSystem]), fmtK(k[fixedcontext.KindBuiltinTools]), fmtK(k[fixedcontext.KindMCPTools]))
	if own := k[fixedcontext.KindOwnTools]; own > 0 {
		parts += ", Downshift's own MCP tools " + fmtK(own)
	}
	text := fmt.Sprintf("about %s %s of system prompt and tool definitions resent every turn (%s)", fmtK(total), unit, parts)
	if sum.Calibrated == 0 {
		text += fmt.Sprintf("; tokens not estimated: no session among the last %s started fresh, so chars per token could not be measured", plural(sum.Sessions, "session"))
	} else {
		text += fmt.Sprintf("; %d%% of input tokens over the last %s", int(math.Round(sum.ShareOfInput*100)), plural(sum.Sessions, "session"))
	}
	if truncated {
		text += fmt.Sprintf("; read %d of %d sessions in %ds", sum.Sessions, fixedContextSessions, int(fixedContextBudget/time.Second))
	}
	if k[fixedcontext.KindOwnTools] > 0 {
		text += "; the Downshift share is its MCP tool definitions only (skills and MCP instructions not measured), informational; to leave the MCP server out run `downshift setup --no-mcp`"
	}
	return text
}
