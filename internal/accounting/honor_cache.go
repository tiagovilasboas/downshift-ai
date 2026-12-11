// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// The honor check reads harness transcripts, which takes seconds, so only
// `report` runs it. It leaves its verdicts in a small cache and the fast
// surfaces (stats, session, the panel, export) read them back, so every
// surface that says "checked" shows the same net as the report. A cached
// verdict is a fact about one immutable log row, so the cache is keyed per row
// and needs no window: a surface uses the verdicts of the rows in its own
// window and counts the rows that have none as not yet checked.

// HonorVerdictCache holds one verdict per post-run row: the code of the
// verdict and when it was reached. Keys are hashes of the row, never a path,
// prompt or id.
type HonorVerdictCache map[string]CachedVerdict

// CachedVerdict is one row's verdict (V: h honored, n not found, u unverified,
// t no transcript) and the unix second the check ran (T).
type CachedVerdict struct {
	V string `json:"v"`
	T int64  `json:"t"`
}

// honorRowKey identifies a post-run row by hashing the fields that make it
// unique in the log (all of them already hashed or numeric there).
func honorRowKey(ev execwrap.Event) string {
	h := sha256.Sum256([]byte(strings.Join([]string{
		ev.TS, ev.Harness, ev.Session, ev.ToolUse, ev.Kept,
		strconv.FormatInt(ev.RawBytes, 10), strconv.FormatInt(ev.EmittedBytes, 10),
	}, "\x1f")))
	return hex.EncodeToString(h[:12])
}

func isPostRunCut(ev execwrap.Event) bool {
	return ev.Entry == entryPostToolUse && ev.Compacted
}

var verdictCodes = map[string]string{
	execwrap.HonorHonored: "h", execwrap.HonorNotFound: "n",
	execwrap.HonorUnverified: "u", execwrap.HonorNoTranscript: "t",
}

func verdictFromCode(c string) string {
	for v, code := range verdictCodes {
		if code == c {
			return v
		}
	}
	return ""
}

// HonorVerdictsOf collects the verdicts ApplyHonor left on the post-run rows of
// evs whose time is at or after since (zero: every row), stamped with at.
func HonorVerdictsOf(evs []execwrap.Event, since, at time.Time) HonorVerdictCache {
	out := HonorVerdictCache{}
	for _, ev := range evs {
		code, ok := verdictCodes[ev.Honor]
		if !ok || !isPostRunCut(ev) {
			continue
		}
		if t, err := time.Parse(time.RFC3339, ev.TS); !since.IsZero() && (err != nil || t.Before(since)) {
			continue
		}
		out[honorRowKey(ev)] = CachedVerdict{V: code, T: at.Unix()}
	}
	return out
}

// ApplyCachedHonor returns evs with the cached verdict on every post-run row
// that has one and no verdict yet, and the check state of the rows inside
// scope. evs is not changed. A nil cache changes nothing.
func ApplyCachedHonor(evs []execwrap.Event, cache HonorVerdictCache, scope Scope, now time.Time) ([]execwrap.Event, HonorState) {
	out := make([]execwrap.Event, len(evs))
	copy(out, evs)
	for i, ev := range out {
		if !isPostRunCut(ev) || ev.Honor != "" {
			continue
		}
		if v, ok := cache[honorRowKey(ev)]; ok {
			out[i].Honor = verdictFromCode(v.V)
		}
	}
	return out, HonorStateOf(scopeExec(out, scope, now), cache)
}

// HonorState is how much of a window's post-run cuts has a verdict. Checked
// counts rows with one (from this run or the cache), At the oldest check among
// them, so "checked <when>" never overstates how fresh the net is.
type HonorState struct {
	Total   int       `json:"post_run_cuts"`
	Checked int       `json:"checked"`
	At      time.Time `json:"-"`
}

// HonorStateOf counts the post-run rows of scoped and, from cache, when they
// were checked. A row carrying a verdict the cache does not know (the report
// ran it just now) is checked with At unset.
func HonorStateOf(scoped []execwrap.Event, cache HonorVerdictCache) HonorState {
	var s HonorState
	for _, ev := range scoped {
		if !isPostRunCut(ev) {
			continue
		}
		s.Total++
		if ev.Honor == "" {
			continue
		}
		s.Checked++
		if v, ok := cache[honorRowKey(ev)]; ok && v.T > 0 {
			if t := time.Unix(v.T, 0); s.At.IsZero() || t.Before(s.At) {
				s.At = t
			}
		}
	}
	return s
}

// Honor check states as JSON and text show them.
const (
	HonorStateNone       = "none"        // no post-run cut in the window
	HonorStateChecked    = "checked"     // every cut has a verdict
	HonorStatePartial    = "partial"     // some cuts have a verdict
	HonorStateNotChecked = "not_checked" // none has
)

// StateName is one of the HonorState* constants.
func (s HonorState) StateName() string {
	switch {
	case s.Total == 0:
		return HonorStateNone
	case s.Checked >= s.Total:
		return HonorStateChecked
	case s.Checked == 0:
		return HonorStateNotChecked
	}
	return HonorStatePartial
}

// Note is the one line every surface prints for the check state, in these
// words everywhere. Empty when the window has no post-run cut.
func (s HonorState) Note() string {
	when := "now"
	if !s.At.IsZero() {
		when = s.At.Local().Format("2006-01-02 15:04")
	}
	switch s.StateName() {
	case HonorStateChecked:
		return fmt.Sprintf("Post-run cuts checked against the transcripts (%s): a post-run cut counts only when the model got it. Pre-run and direct runs print through the shell tool and are not checked.", when)
	case HonorStatePartial:
		return fmt.Sprintf("Post-run cuts partly checked (%s): %d of %d have a verdict; the other %d count as saved, so this net is provisional and higher than `downshift report`'s until report verifies them.", when, s.Checked, s.Total, s.Total-s.Checked)
	case HonorStateNotChecked:
		return HonorUncheckedNote
	}
	return ""
}
