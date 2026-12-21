// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"path/filepath"
	"strings"
	"time"
)

// Turns counts, for the main session of one harness, the turns that edited
// code and how each of them ended: the last recognised check after the last
// edit passed (Verified) or failed (Failed); no check ran after the last edit
// (Unchecked); or a check ran but the transcript does not show its result
// (Unknown). A turn runs from one user prompt to the next. Counts only.
type Turns struct {
	Total       int     `json:"turns"`
	Edit        int     `json:"edit_turns"`
	Verified    int     `json:"verified"`
	Failed      int     `json:"failed"`
	Unchecked   int     `json:"unchecked"`
	Unknown     int     `json:"unknown"`
	VerifiedPct float64 `json:"verified_pct"`
	// LinesP50 and LinesP90 are percentiles of the lines added to code files
	// per edit turn (turns_lines.go).
	LinesP50 int `json:"lines_added_p50"`
	LinesP90 int `json:"lines_added_p90"`
	lines    []int
}

func (t *Turns) addAll(o Turns) {
	t.Total += o.Total
	t.Edit += o.Edit
	t.Verified += o.Verified
	t.Failed += o.Failed
	t.Unchecked += o.Unchecked
	t.Unknown += o.Unknown
	t.lines = append(t.lines, o.lines...)
}

type itemKind int

const (
	itemPrompt itemKind = iota // a user prompt: a new turn starts
	itemEdit                   // an edit to a code file
	itemCheck                  // a recognised check call, paired with its result by id
	itemResult                 // the result of a call
)

type checkStatus int

const (
	statusUnknown checkStatus = iota
	statusPassed
	statusFailed
)

// turnItem is what one transcript line says about turns. It holds no text.
type turnItem struct {
	kind itemKind
	at   time.Time // the prompt's time
	id   string
	// promptKey is a privacy-safe hash or identifier of the prompt starting a turn.
	promptKey string
	// ambiguous marks a check whose call result does not show how the check
	// ended: it shares the call with other commands, or it ran in the background.
	ambiguous bool
	status    checkStatus
	lines     int // lines an edit added
}

// turnParser turns one transcript line into turn items, in the order they
// happened; nil for a line that says nothing about turns.
type turnParser func(line []byte) []turnItem

// turnTracker follows the turns of one transcript in order.
type turnTracker struct {
	cutoff    time.Time
	dd        *dedupState
	open      bool
	at        time.Time
	promptKey string
	itemIDs   []string
	promptSeq map[string]int
	edited    bool
	added     int    // lines the turn's edits added
	lastID    string // the last check called after the last edit
	checks    map[string]bool
	results   map[string]checkStatus
	out       Turns
}

func newTurnTracker(cutoff time.Time, dd *dedupState) *turnTracker {
	return &turnTracker{
		cutoff:    cutoff,
		dd:        dd,
		promptSeq: map[string]int{},
		checks:    map[string]bool{},
		results:   map[string]checkStatus{},
	}
}

// mainTurns returns parse for a main-session transcript and nil for a
// subagent's, which holds the subagent's turns, not the main session's.
func mainTurns(path string, parse turnParser) turnParser {
	if filepath.Base(filepath.Dir(path)) == "subagents" {
		return nil
	}
	return parse
}

// feed adds what one transcript line says about turns; a nil parse reads none.
func (tt *turnTracker) feed(parse turnParser, line []byte) {
	if parse == nil {
		return
	}
	for _, it := range parse(line) {
		tt.add(it)
	}
}

// flush ends the file: it closes the open turn and adds the counts to into.
func (tt *turnTracker) flush(into *Turns) {
	tt.close()
	into.addAll(tt.out)
}

func (tt *turnTracker) add(it turnItem) {
	if it.kind == itemPrompt {
		tt.close()
		tt.open, tt.at, tt.promptKey = true, it.at, it.promptKey
		return
	}
	tt.open = true
	switch it.kind {
	case itemEdit:
		tt.edited, tt.lastID = true, ""
		tt.added += it.lines
		if it.id != "" {
			tt.itemIDs = append(tt.itemIDs, it.id)
		}
	case itemCheck:
		if it.id != "" && len(tt.checks) < maxPending {
			tt.checks[it.id] = it.ambiguous
			tt.lastID = it.id
			tt.itemIDs = append(tt.itemIDs, it.id)
		}
	case itemResult:
		if _, ok := tt.checks[it.id]; ok {
			tt.results[it.id] = it.status
		}
	}
}

// close ends the open turn and counts it when it started inside the window.
func (tt *turnTracker) close() {
	if !tt.open {
		return
	}
	if (tt.at.IsZero() || !tt.at.Before(tt.cutoff)) && tt.markTurnSeen() {
		tt.out.Total++
		if tt.edited {
			tt.out.Edit++
			tt.out.lines = append(tt.out.lines, tt.added)
			switch tt.verdict() {
			case statusPassed:
				tt.out.Verified++
			case statusFailed:
				tt.out.Failed++
			default:
				if tt.lastID == "" {
					tt.out.Unchecked++
				} else {
					tt.out.Unknown++
				}
			}
		}
	}
	tt.open, tt.edited, tt.added, tt.lastID, tt.promptKey, tt.at = false, false, 0, "", "", time.Time{}
	tt.itemIDs = nil
	clear(tt.checks)
	clear(tt.results)
}

// verdict is the status of the last check after the last edit.
func (tt *turnTracker) verdict() checkStatus {
	if tt.lastID == "" || tt.checks[tt.lastID] {
		return statusUnknown
	}
	return tt.results[tt.lastID]
}

// nonCodeExt are the extensions whose edits do not count as code.
var nonCodeExt = map[string]bool{
	".md": true, ".mdx": true, ".markdown": true, ".txt": true, ".rst": true, ".adoc": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true, ".ico": true, ".pdf": true,
}

// isCodePath reports whether an edited path counts as code. An unknown path
// (empty) counts as code.
func isCodePath(p string) bool {
	base := p[strings.LastIndexAny(p, `/\`)+1:]
	i := strings.LastIndexByte(base, '.')
	if i < 0 {
		return true
	}
	return !nonCodeExt[strings.ToLower(base[i:])]
}
