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

// Session is what one session log says about its fixed context.
type Session struct {
	Start          time.Time
	Subagent       bool
	Logged         bool   // the log carried system prompt and tool definitions
	Parts          []Part // first API turn, deferred tools excluded
	OtherChars     int    // other first-turn content, length only
	PrefixChars    int64  // system and tool chars summed over every request
	FirstTurnInput int64  // input + cache write + cache read, first unique message id
	InputSide      int64  // the same over every unique message id
	Turns          int
}

// Summary is the read-out over many sessions.
type Summary struct {
	Sessions, Logged int
	CharsPerToken    float64        // median calibration; 0 when Logged == 0
	PerTurnTokens    int64          // median over logged sessions of first-turn parts / ratio
	ByKind           map[Kind]int64 // median tokens per kind
	ShareOfInput     float64        // sum(PrefixChars/ratio) / sum(InputSide), logged sessions only
}

func (s Session) partChars() int {
	n := 0
	for _, p := range s.Parts {
		n += p.Chars
	}
	return n
}

// usable reports whether the session can calibrate a chars-per-token ratio.
func (s Session) usable() bool {
	return s.Logged && s.FirstTurnInput > 0 && s.partChars() > 0
}

// Summarize calibrates chars per token from the sessions' own first-turn usage
// (median, never a fixed ratio) and prices the fixed context with it.
func Summarize(sessions []Session) Summary {
	sum := Summary{Sessions: len(sessions), ByKind: map[Kind]int64{}}
	var logged []Session
	var ratios []float64
	for _, s := range sessions {
		if !s.usable() {
			continue
		}
		logged = append(logged, s)
		ratios = append(ratios, float64(s.partChars()+s.OtherChars)/float64(s.FirstTurnInput))
	}
	sum.Logged = len(logged)
	if sum.Logged == 0 {
		return sum
	}
	sum.CharsPerToken = median(ratios)
	var totals []float64
	perKind := map[Kind][]float64{}
	var prefix, input float64
	for _, s := range logged {
		totals = append(totals, float64(s.partChars())/sum.CharsPerToken)
		byKind := map[Kind]int{}
		for _, p := range s.Parts {
			byKind[p.Kind] += p.Chars
		}
		for _, k := range []Kind{KindSystem, KindBuiltinTools, KindMCPTools, KindOwnTools} {
			perKind[k] = append(perKind[k], float64(byKind[k])/sum.CharsPerToken)
		}
		prefix += float64(s.PrefixChars) / sum.CharsPerToken
		input += float64(s.InputSide)
	}
	sum.PerTurnTokens = int64(math.Round(median(totals)))
	for k, v := range perKind {
		sum.ByKind[k] = int64(math.Round(median(v)))
	}
	if input > 0 {
		sum.ShareOfInput = prefix / input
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
