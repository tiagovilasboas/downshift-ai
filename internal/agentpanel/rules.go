// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
)

// The mod's thresholds (features/agents/stale.ts, metrics/agent-row.ts).
const (
	StaleAfter   = 120 * time.Second
	GoneAfter    = 600 * time.Second
	MaxAgentRows = 5
)

// Look is a status's mark and colour (shared/ui/status.ts).
type Look struct{ Mark, Color string }

var looks = map[string]Look{
	Running: {"◐", "accent"}, Stale: {"◌", "warn"}, Completed: {"✓", "done"},
	Failed: {"✗", "fail"}, Blocked: {"⊘", "warn"}, Cancelled: {"–", "muted"}, Pending: {"○", "muted"},
}

// LookOf returns the status's mark and colour, pending for an unknown status.
func LookOf(status string) Look {
	if l, ok := looks[status]; ok {
		return l
	}
	return looks[Pending]
}

// Clean keeps printable text only, cut to limit runes: no control sequence
// reaches a terminal or the app.
func Clean(s string, limit int) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n == limit {
			break
		}
		if unicode.IsPrint(r) {
			b.WriteRune(r)
			n++
		}
	}
	return b.String()
}

// Round is JavaScript's Math.round: halves go up.
func Round(x float64) int { return int(math.Floor(x + 0.5)) }

// Elapsed is format.ts elapsed: 42s, 3m 07s, 2h 5m.
func Elapsed(d time.Duration) string {
	s := Round(math.Max(0, d.Seconds()))
	if s < 60 {
		return fmt.Sprintf("%ds", s)
	}
	m := s / 60
	if m < 60 {
		return fmt.Sprintf("%dm %02ds", m, s%60)
	}
	return fmt.Sprintf("%dh %dm", m/60, m%60)
}

// Sweep is stale.ts: the harness's states in the mod's vocabulary, a running
// agent silent past StaleAfter marked stale and kept live until GoneAfter.
// An interrupted or closed turn with no answer is cancelled, never completed.
func Sweep(agents []Agent, now time.Time) []Agent {
	out := make([]Agent, 0, len(agents))
	for _, a := range agents {
		switch a.Status {
		case "interrupted", "closed":
			a.Status = Cancelled
		}
		if _, ok := looks[a.Status]; !ok {
			a.Status = Pending
		}
		touched := a.Touched
		if touched.IsZero() {
			touched = a.Started
		}
		if touched.IsZero() {
			touched = now
		}
		ended := !a.Ended.IsZero() && !a.Ended.After(now)
		if ended && (a.Status == Running || a.Status == Stale) {
			a.Status = Completed
		}
		if a.Status == Running && !ended && now.Sub(touched) > StaleAfter {
			a.Status = Stale
		}
		a.live = !ended && (a.Status == Running || (a.Status == Stale && now.Sub(touched) <= GoneAfter))
		out = append(out, a)
	}
	return out
}

// Counts of a swept list, as normalize.ts agentCounts: only a running agent
// is active; a stale one stays live for its row but is counted as stale.
type Counts struct{ Total, Active, Failed, Stale int }

func countOf(agents []Agent) Counts {
	c := Counts{Total: len(agents)}
	for _, a := range agents {
		if a.Status == Running {
			c.Active++
		}
		if a.Status == Failed {
			c.Failed++
		}
		if a.Status == Stale {
			c.Stale++
		}
	}
	return c
}

// rows is agent-row.ts agentRows: live and failed first in spawn order, then
// the latest finished to fill the cap; hidden counts the looks left out.
func rows(agents []Agent) (shown []Agent, hidden int) {
	var look, done []Agent
	for _, a := range agents {
		if a.live || a.Status == Failed {
			look = append(look, a)
		} else {
			done = append(done, a)
		}
	}
	if len(look) == 0 {
		return nil, 0
	}
	n := min(len(look), MaxAgentRows)
	shown = append(shown, look[:n]...)
	for i := len(done) - 1; i >= 0 && len(shown) < MaxAgentRows; i-- {
		shown = append(shown, done[i])
	}
	return shown, len(look) - n
}

// meter is format.ts meter: fill and track of a cells-wide bar.
func meter(cells int, percent *int) (string, string) {
	n := max(1, cells)
	if percent == nil {
		return "", strings.Repeat("━", n)
	}
	halves := Round(float64(min(100, max(0, *percent))) / 100 * float64(n) * 2)
	full := halves / 2
	fill := strings.Repeat("━", full)
	if halves%2 == 1 {
		fill += "╸"
	}
	return fill, strings.Repeat("━", n-full-halves%2)
}

// fit is format.ts fit: cut to width cells with an ellipsis.
func fit(s string, width int) string {
	r := []rune(s)
	if width <= 1 {
		return ""
	}
	if len(r) <= width {
		return s
	}
	return string(r[:width-1]) + "…"
}

// progress is tasks/board.ts progressOf for a plain task list.
type progress struct {
	Total, Completed, Blocked, Running int
	Percent                            *int
}

func progressOf(tasks []Task) progress {
	p := progress{Total: len(tasks)}
	for _, t := range tasks {
		switch t.Status {
		case Completed:
			p.Completed++
		case Blocked:
			p.Blocked++
		case Running:
			p.Running++
		}
	}
	if p.Total > 0 {
		pct := Round(100 * float64(p.Completed) / float64(p.Total))
		p.Percent = &pct
	}
	return p
}
