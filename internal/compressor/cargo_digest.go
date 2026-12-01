// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// The stored digest of a failed cargo build, check or clippy run (see
// StoredDigest): used only once CCR kept the raw output. The lossless form
// keeps every error frame whole, which on a run of dozens of errors is most of
// the output; the digest keeps the counts, the first frames whole, one
// `file:line:col message` row per further error while the budget lasts, and
// counts the rest. Every error is counted, and the original is retrievable.

const (
	// cargoDigestFrames is the room for the frames printed whole, from the
	// first error on (at least one frame is always printed whole).
	cargoDigestFrames = 1 << 10
	// cargoDigestBudget is the most the digest prints before its marker, and
	// the size the lossless rewrite must pass before it is replaced.
	cargoDigestBudget = 3 << 10
	// cargoDigestRowMax cuts a row's message so one long message cannot eat
	// the room of many errors.
	cargoDigestRowMax = 90
	// cargoDigestTopN is how many error kinds the header ranks.
	cargoDigestTopN = 5
)

var (
	reCargoDigestHeader = lazyre.New(`^error(?:\[([A-Za-z0-9]+)\])?:\s+(.*)$`)
	// The lint a clippy frame links to: ".../index.html#len_zero".
	reCargoDigestLint = lazyre.New(`rust-clippy/[^\s#]*#([a-z0-9_]+)\s*$`)
)

// cargoDigestFrame is one error frame of the failed run.
type cargoDigestFrame struct {
	lines []string // the frame as the lossless form prints it
	msg   string
	loc   string // file:line:col, "" when the frame has no location
	kind  string // code, clippy lint or the message with its `names` cut
}

// cargoFailedDigest returns the stored digest of a failed cargo run, or false
// when input is not one, holds a line the grammar does not know (the run stays
// lossless) or the lossless form already fits cargoDigestBudget.
func cargoFailedDigest(input []byte) ([]byte, bool) {
	if len(input) == 0 || len(input) > MaxProcessableBytes {
		return nil, false
	}
	text, ok := plainFailedCargoBuildText(input)
	if !ok {
		return nil, false
	}
	s := string(text)
	d := condenseCargoDiagnostics(strings.Split(strings.TrimSuffix(s, "\n"), "\n"), true)
	if d.errN == 0 || d.unknown > 0 {
		return nil, false
	}
	if len(renderCargoDiagnostics(d, s)) <= cargoDigestBudget {
		return nil, false
	}
	frames, tail := splitCargoErrorFrames(d.rest)
	if len(frames) != d.errN {
		return nil, false
	}
	return []byte(renderCargoDigest(d, frames, tail, cargoToolLabel(s))), true
}

// splitCargoErrorFrames cuts the kept lines into error frames; the cargo
// roll-up lines ("could not compile ...") come back apart.
func splitCargoErrorFrames(rest []string) (frames []cargoDigestFrame, tail []string) {
	for _, l := range rest {
		switch {
		case isCargoRollUp(l):
			tail = append(tail, l)
		case isCargoErrorFrame(l):
			f := cargoDigestFrame{lines: []string{l}, msg: l}
			if m := reCargoDigestHeader.FindStringSubmatch(l); m != nil {
				f.msg, f.kind = m[2], m[1]
			}
			frames = append(frames, f)
		case len(frames) > 0:
			f := &frames[len(frames)-1]
			f.lines = append(f.lines, l)
			if m := reCargoDiagLocation.FindStringSubmatch(l); m != nil && f.loc == "" {
				f.loc = m[1]
			}
			if m := reCargoDigestLint.FindStringSubmatch(l); m != nil && f.kind == "" {
				f.kind = "clippy::" + m[1]
			}
		}
	}
	for i := range frames {
		if frames[i].kind == "" {
			frames[i].kind = strings.TrimSpace(reCargoQuoted.ReplaceAllString(frames[i].msg, "`…`"))
		}
	}
	return frames, tail
}

func (f cargoDigestFrame) row() string {
	msg := f.msg
	if r := []rune(msg); len(r) > cargoDigestRowMax {
		msg = string(r[:cargoDigestRowMax-1]) + "…"
	}
	if f.loc == "" {
		return msg + "\n"
	}
	return f.loc + " " + msg + "\n"
}

func renderCargoDigest(d *cargoDiagnostics, frames []cargoDigestFrame, tail []string, label string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s, %s\n", label, pluralCount(d.errN, "error", "errors"), pluralCount(d.warnN, "warning", "warnings"))
	counts := map[string]int{}
	var order []string
	for _, f := range frames {
		if counts[f.kind] == 0 {
			order = append(order, f.kind)
		}
		counts[f.kind]++
	}
	if len(order) > 0 {
		ranked := append([]string(nil), order...)
		sort.SliceStable(ranked, func(i, j int) bool { return counts[ranked[i]] > counts[ranked[j]] })
		if len(ranked) > cargoDigestTopN {
			ranked = ranked[:cargoDigestTopN]
		}
		parts := make([]string, len(ranked))
		for i, k := range ranked {
			parts[i] = fmt.Sprintf("%s ×%d", k, counts[k])
		}
		b.WriteString("top: " + strings.Join(parts, ", ") + "\n")
	}
	tailLen := 0
	for _, l := range tail {
		tailLen += len(l) + 1
	}
	shown := 0
	for shown < len(frames) {
		add := strings.Join(frames[shown].lines, "\n") + "\n"
		if shown > 0 && len(add) > cargoDigestFrames-b.Len() {
			break
		}
		b.WriteString(add)
		shown++
	}
	rows := shown
	for ; rows < len(frames); rows++ {
		row := frames[rows].row()
		if b.Len()+len(row)+tailLen+len(moreErrors(len(frames)-rows)) > cargoDigestBudget {
			break
		}
		b.WriteString(row)
	}
	if rows < len(frames) {
		b.WriteString(moreErrors(len(frames) - rows))
	}
	for _, l := range tail {
		b.WriteString(l + "\n")
	}
	return b.String()
}

func moreErrors(n int) string { return fmt.Sprintf("… %d more errors\n", n) }
