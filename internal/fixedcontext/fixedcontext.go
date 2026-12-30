// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package fixedcontext measures the fixed context a harness resends on every
// turn: the system prompt and the tool definitions. It holds lengths and token
// counts only, never prompt text or file paths, and imports nothing from this
// module. Adapters translate a harness log into a Session; this package does
// the arithmetic.
//
// Downshift by Tiago Vilas Boas
// https://github.com/tiagovilasboas/downshift-ai
package fixedcontext

import (
	"math"
	"sort"
	"time"
)

// Kind names one part of the fixed context.
type Kind string

const (
	KindSystem       Kind = "system"
	KindBuiltinTools Kind = "builtin-tools"
	KindMCPTools     Kind = "mcp-tools"
	KindOwnTools     Kind = "downshift-tools"
)

// Part is the length of one kind of content on the first API turn.
type Part struct {
	Kind  Kind
	Owner string // MCP server name, else empty
	Chars int
}

// ToolDef is one tool definition the harness sent: name and length only.
type ToolDef struct {
	Name     string
	Deferred bool // loaded on demand, so it costs nothing until used
	MCP      bool // an MCP tool (mcp__ prefix)
	Own      bool // a tool of Downshift's own MCP server
	Chars    int  // length of the serialized definition
}

// Session is what one session log says about its fixed context.
type Session struct {
	Start          time.Time
	Subagent       bool
	Logged         bool   // the log carried system prompt and tool definitions
	Fresh          bool   // the first request was a genuine fresh start: it may calibrate the ratio
	Parts          []Part // first API turn, deferred tools excluded
	OtherChars     int    // other first-turn content (messages, attachments), length only
	PrefixChars    int64  // system and tool chars summed over every request
	FirstTurnInput int64  // input + cache write + cache read, first unique message id
	InputSide      int64  // the same over every unique message id
	Turns          int
	Tools          []ToolDef      // first API turn, deferred tools included; empty when the log has none
	Calls          map[string]int // tool_use count by tool name over the whole log
	Dir            string         // working directory the session ran in; in memory only, never stored or printed
}

// A calibrated chars-per-token ratio outside this band is not believed: it
// means the first request carried content the log does not show (or the reverse).
const (
	MinCharsPerToken = 1.5
	MaxCharsPerToken = 6.0
)

// Summary is the read-out over many sessions.
type Summary struct {
	Sessions, Logged int            // Logged: sessions whose log carries the parts
	Calibrated       int            // sessions that voted on the ratio
	CharsPerToken    float64        // median over calibrated sessions; 0 when Calibrated == 0
	PerTurnChars     int64          // median over logged sessions of first-turn part chars
	ByKindChars      map[Kind]int64 // median chars per kind
	PerTurnTokens    int64          // PerTurnChars / ratio; 0 when not calibrated
	ByKind           map[Kind]int64 // median tokens per kind; empty when not calibrated
	ShareOfInput     float64        // sum(PrefixChars/ratio) / sum(InputSide), logged sessions; 0 when not calibrated
}

func (s Session) partChars() int {
	n := 0
	for _, p := range s.Parts {
		n += p.Chars
	}
	return n
}

// ratio is the session's own chars per token, or 0 when it may not vote: it
// must have started fresh, carry usage, and land inside the plausible band.
func (s Session) ratio() float64 {
	if !s.Fresh || s.partChars() == 0 || s.FirstTurnInput <= 0 {
		return 0
	}
	r := float64(s.partChars()+s.OtherChars) / float64(s.FirstTurnInput)
	if r < MinCharsPerToken || r > MaxCharsPerToken {
		return 0
	}
	return r
}

var summaryKinds = []Kind{KindSystem, KindBuiltinTools, KindMCPTools, KindOwnTools}

// Summarize calibrates chars per token from the fresh sessions' own first-turn
// usage (median, never a fixed ratio) and prices every logged session with it.
// A session that cannot calibrate is still priced but does not vote. With no
// calibrating session the sizes stay in characters and no token figure is made.
func Summarize(sessions []Session) Summary {
	sum := Summary{Sessions: len(sessions), ByKind: map[Kind]int64{}, ByKindChars: map[Kind]int64{}}
	var logged []Session
	var ratios []float64
	for _, s := range sessions {
		if s.Logged && s.partChars() > 0 {
			logged = append(logged, s)
		}
		if r := s.ratio(); r > 0 && s.Logged {
			ratios = append(ratios, r)
		}
	}
	sum.Logged, sum.Calibrated = len(logged), len(ratios)
	if sum.Logged == 0 {
		return sum
	}
	totals := make([]float64, 0, len(logged))
	perKind := map[Kind][]float64{}
	var prefix, input float64
	for _, s := range logged {
		totals = append(totals, float64(s.partChars()))
		byKind := map[Kind]int{}
		for _, p := range s.Parts {
			byKind[p.Kind] += p.Chars
		}
		for _, k := range summaryKinds {
			perKind[k] = append(perKind[k], float64(byKind[k]))
		}
		prefix += float64(s.PrefixChars)
		input += float64(s.InputSide)
	}
	sum.PerTurnChars = int64(math.Round(median(totals)))
	for k, v := range perKind {
		sum.ByKindChars[k] = int64(math.Round(median(v)))
	}
	if len(ratios) == 0 {
		return sum
	}
	sum.CharsPerToken = median(ratios)
	sum.PerTurnTokens = int64(math.Round(float64(sum.PerTurnChars) / sum.CharsPerToken))
	for k, v := range sum.ByKindChars {
		sum.ByKind[k] = int64(math.Round(float64(v) / sum.CharsPerToken))
	}
	if input > 0 {
		sum.ShareOfInput = prefix / sum.CharsPerToken / input
	}
	return sum
}

func median(v []float64) float64 {
	sort.Float64s(v)
	n := len(v)
	if n%2 == 1 {
		return v[n/2]
	}
	return (v[n/2-1] + v[n/2]) / 2
}
