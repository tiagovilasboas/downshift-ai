// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"math"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

const (
	rareMCPMaxCallShare = 0.05
	rareMCPMinChars     = 4000
)

// addFixedContextFacts judges, per harness with a readable context log, from
// the report's one read of that log (main and subagent sessions, newest
// first). It keeps the newest unusedToolsLimit sessions, the evidence doctor's
// unused-tools row judges from; a read the time budget cut before that many
// judges nothing and marks the list partial.
func addFixedContextFacts(in *accounting.NextStepsInput, home string, collect func(core.NamedCaps) fixedSessions) {
	for _, h := range core.AllHarnessCaps() {
		if _, ok := fixedContextReaders[h.Caps.ContextLogFormat]; !ok {
			continue
		}
		got, ok := judgedSessions(collect(h))
		if !ok {
			in.Partial = true
			continue
		}
		sessions := 0
		for _, s := range got {
			if len(s.Tools) > 0 {
				sessions++
			}
		}
		ratio := mainCharsPerToken(got)
		if h.Caps.ToolDenyKey != "" {
			cands := notYetDenied(fixedcontext.Unused(got, h.Caps.ToolDenyProtected, unusedToolsMinSessions), h.Caps, home)
			if len(cands) > 0 {
				chars := 0
				for _, c := range cands {
					chars += c.Chars
				}
				in.UnusedTools = append(in.UnusedTools, accounting.UnusedToolsFact{
					Harness: h.Harness, Tools: len(cands), Sessions: sessions, Chars: chars, Tokens: perTurnTokens(chars, ratio)})
			}
		}
		if servers := fixedcontext.UnusedMCP(got, unusedToolsMinSessions); len(servers) > 0 {
			s := servers[0]
			in.UnusedMCP = append(in.UnusedMCP, accounting.UnusedMCPFact{
				Harness: h.Harness, Server: s.Name, Sessions: s.Sessions, Chars: s.Chars, Tokens: perTurnTokens(s.Chars, ratio)})
		}
		if rare := fixedcontext.RareMCP(got, unusedToolsMinSessions, rareMCPMaxCallShare, rareMCPMinChars); len(rare) > 0 {
			s := rare[0]
			in.RareMCP = append(in.RareMCP, accounting.RareMCPFact{
				Harness: h.Harness, Server: s.Name, Sessions: s.Sessions, CalledSessions: s.CalledSessions, Chars: s.Chars, Tokens: perTurnTokens(s.Chars, ratio)})
		}
	}
}

// perTurnTokens converts characters with the calibrated ratio; 0 when none.
func perTurnTokens(chars int, ratio float64) int64 {
	if ratio <= 0 {
		return 0
	}
	return int64(math.Round(float64(chars) / ratio))
}

// judgedSessions is the newest unusedToolsLimit sessions of a context-log
// read, the evidence the tool and MCP steps judge from; ok is false when the
// time budget cut the read before that many.
func judgedSessions(read fixedSessions) ([]fixedcontext.Session, bool) {
	got := read.sessions
	if read.truncated && len(got) < unusedToolsLimit {
		return nil, false
	}
	if len(got) > unusedToolsLimit {
		got = got[:unusedToolsLimit]
	}
	return got, true
}

// mainCharsPerToken is the calibrated ratio over the main sessions; 0 when none.
func mainCharsPerToken(got []fixedcontext.Session) float64 {
	var main []fixedcontext.Session
	for _, s := range got {
		if !s.Subagent {
			main = append(main, s)
		}
	}
	return fixedcontext.Summarize(main).CharsPerToken
}
