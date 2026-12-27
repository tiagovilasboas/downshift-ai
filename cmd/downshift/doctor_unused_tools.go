// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// Doctor lists built-in tools that were loaded but never called over the last
// unusedToolsDays days. Main and subagent logs both count: a deny applies to
// subagents too. The row warns once the tools-deny study passed (cache reads
// -32.8%, billable unchanged): docs/evidence/tools-deny-study-2026-12-09.md.
const (
	unusedToolsLimit       = 100
	unusedToolsMinSessions = 10
)

// checkUnusedTools adds one row per harness that declares a tool deny switch
// (HarnessCapabilities.ToolDenyKey) and a readable log. It warns only when a
// tool is unused and not yet denied; it never writes.
func checkUnusedTools(rep *doctorReport, env doctorEnv) {
	if env.Home == "" {
		return
	}
	for _, h := range core.AllHarnessCaps() {
		if env.Harness == "" && isSkippedHarness(rep, h.Harness) {
			continue
		}
		read, ok := fixedContextReaders[h.Caps.ContextLogFormat]
		if !ok || h.Caps.ToolDenyKey == "" {
			continue
		}
		root := filepath.Join(env.Home, filepath.FromSlash(h.Caps.ContextLogDir))
		rep.add(unusedToolsRow(h.Harness, root, h.Caps, env.Home, read))
	}
}

// unusedEvidence is what the doctor row and `tools deny-unused` judge from.
type unusedEvidence struct {
	cands         []fixedcontext.Candidate
	sessions      int     // sessions with tool definitions
	charsPerToken float64 // 0 when not calibrated
	read          int     // sessions kept by the read
	truncated     bool    // the time budget cut the read short
}

// collectUnused reads the newest sessions under root (keep, when set, picks
// which count) and lists the built-in tools none of them called. When keep is
// nil, it uses the per-log disk cache so repeated full-history reads skip
// unchanged logs and partial reads make progress toward a full one.
func collectUnused(harness, root string, protected []string, read func(string) (fixedcontext.Session, bool), keep func(fixedcontext.Session) bool, budget time.Duration) unusedEvidence {
	now := time.Now()
	var got []fixedcontext.Session
	var truncated bool
	if keep == nil {
		got, truncated = collectUnusedCached(harness, root, read, now, now.Add(budget))
	} else {
		pick := func(p string) (fixedcontext.Session, bool) {
			s, ok := read(p)
			return s, ok && keep(s)
		}
		got, _, truncated = fixedcontext.Collect(root, now.AddDate(0, 0, -fixedContextDays), unusedToolsLimit, now.Add(budget), pick)
	}
	ev := unusedEvidence{cands: fixedcontext.Unused(got, protected, unusedToolsMinSessions), read: len(got), truncated: truncated}
	var main []fixedcontext.Session
	for _, s := range got {
		if len(s.Tools) > 0 {
			ev.sessions++
		}
		if !s.Subagent {
			main = append(main, s)
		}
	}
	ev.charsPerToken = fixedcontext.Summarize(main).CharsPerToken
	return ev
}

func collectUnusedCached(harness, root string, read func(string) (fixedcontext.Session, bool), now, deadline time.Time) ([]fixedcontext.Session, bool) {
	disk := loadFixedContextCache()
	defer disk.save(now)
	var got []fixedcontext.Session
	for _, f := range fixedcontext.List(root, now.AddDate(0, 0, -fixedContextDays)) {
		if len(got) >= unusedToolsLimit {
			break
		}
		if e, ok := disk.lookupOrNil(harness, f); ok {
			if e.OK {
				got = append(got, e.Session)
			}
			continue
		}
		if time.Now().After(deadline) {
			return got, true
		}
		s, ok := read(f.Path)
		disk.storeOrNil(harness, f, s, ok, now)
		if ok {
			got = append(got, s)
		}
	}
	return got, false
}

func unusedToolsRow(harness, root string, caps core.HarnessCapabilities, home string, read func(string) (fixedcontext.Session, bool)) doctorCheck {
	ev := collectUnused(harness, root, caps.ToolDenyProtected, read, nil, fixedContextBudget)
	row := doctorCheck{ID: "unused-tools", Harness: harness, Status: doctorOK}
	switch {
	case ev.truncated:
		// Partial data can call a tool "never called" wrongly: no finding.
		row.Detail = fmt.Sprintf("read %d of up to %d sessions in %ds before the time budget ran out; no tool is judged unused from a partial read. `downshift tools deny-unused --scope user --dry-run` reads for longer",
			ev.read, unusedToolsLimit, int(fixedContextBudget/time.Second))
	case ev.sessions < unusedToolsMinSessions:
		row.Detail = fmt.Sprintf("%s with tool definitions in the last %d days, fewer than %d; no tool is judged unused",
			plural(ev.sessions, "session"), fixedContextDays, unusedToolsMinSessions)
	case len(ev.cands) == 0:
		row.Detail = fmt.Sprintf("every loaded built-in tool was called in %d sessions (%d days)", ev.sessions, fixedContextDays)
	default:
		left := notYetDenied(ev.cands, caps, home)
		if len(left) == 0 {
			row.Detail = fmt.Sprintf("every built-in tool unused in %d sessions (%d days) is already denied", ev.sessions, fixedContextDays)
			break
		}
		row.Status = doctorWarn
		row.Detail = unusedToolsText(left, ev.sessions, ev.charsPerToken) +
			". Denying them cuts cache reads, not billable tokens (docs/evidence/tools-deny-study-2026-12-09.md)"
		row.Fix = unusedToolsFix(caps)
	}
	return row
}

// unusedToolsFix names the scope that matches the row's evidence: the row reads
// every session, and only --scope user judges from all of them. Scope user
// edits the user-level settings file, and only after a yes.
func unusedToolsFix(caps core.HarnessCapabilities) string {
	return fmt.Sprintf("downshift tools deny-unused --scope user --dry-run, then downshift tools deny-unused --scope user --yes (edits ~/%s; nothing is written without a yes)", caps.ToolDenyUserFile)
}

// notYetDenied drops the candidates already in the harness's user-scope or
// current-directory deny list. Unreadable or invalid files count as no deny.
func notYetDenied(cands []fixedcontext.Candidate, caps core.HarnessCapabilities, home string) []fixedcontext.Candidate {
	files := []string{filepath.Join(home, filepath.FromSlash(caps.ToolDenyUserFile))}
	if wd, err := os.Getwd(); err == nil {
		files = append(files, filepath.Join(wd, filepath.FromSlash(caps.ToolDenyLocalFile)))
	}
	names := make([]string, len(cands))
	for i, c := range cands {
		names[i] = c.Name
	}
	denied := deniedIn(files, caps.ToolDenyKey, names)
	var left []fixedcontext.Candidate
	for _, c := range cands {
		if !denied[c.Name] {
			left = append(left, c)
		}
	}
	return left
}

// deniedIn says which of names the deny key (dotted path) of the settings
// files lists. Unreadable or invalid files count as no deny.
func deniedIn(files []string, key string, names []string) map[string]bool {
	denied := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		if _, _, present, err := configfile.AppendUnique(b, strings.Split(key, "."), names); err == nil {
			for _, n := range present {
				denied[n] = true
			}
		}
	}
	return denied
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
