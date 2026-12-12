// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// execView is the exec log as a surface shows it: the rows, how completely
// they were read, and how far the post-run cuts are verified. Every surface
// reads the log through it, so they agree on the net and say the same words
// about what they could not check.
type execView struct {
	Events []execwrap.Event
	Read   execwrap.ReadStats
	Honor  accounting.HonorState
	scope  accounting.Scope
	now    time.Time
}

// readRawExecView reads the log with no cached verdicts: the report, which runs
// the real check itself, starts here.
func readRawExecView(scope accounting.Scope) execView {
	evs, st, _ := accounting.ReadExecEventsStats(harnessOutputCaps())
	return execView{Events: evs, Read: st, scope: scope, now: time.Now()}
}

// readExecView reads the log and applies the verdicts the last `report` cached
// to the rows of scope, the fast path of stats, session, the panel and export.
func readExecView(scope accounting.Scope) execView {
	v := readRawExecView(scope)
	v.Events, v.Honor = accounting.ApplyCachedHonor(v.Events, accounting.LoadHonorCache(), scope, v.now)
	return v
}

// withHonorChecked records that the real check ran on evs (days is the report
// window): its verdicts go to the cache and the state reads "checked".
func (v execView) withHonorChecked(evs []execwrap.Event, days int) execView {
	v.Events = evs
	var since time.Time
	if days > 0 {
		since = v.now.Add(-time.Duration(days) * 24 * time.Hour)
	}
	fresh := accounting.HonorVerdictsOf(evs, since, v.now)
	// The state reads the merged cache, not fresh: a final verdict kept from an
	// earlier check keeps its time, so every surface says the same true date.
	// A failed write only leaves the fast surfaces unchecked.
	merged := accounting.StoreHonorVerdicts(fresh, evs)
	v.Honor = accounting.HonorStateOf(accounting.ScopeExec(evs, v.scope, v.now), merged)
	return v
}

// Quality is the JSON block and note lines of the view's figures.
func (v execView) Quality(window string) accounting.DataQuality {
	q := accounting.DataQualityOf(v.Honor, v.Read, window)
	q.AddedLoggedFrom = accounting.AddedLoggedFrom(v.Events, v.scope, v.now)
	q.AddedNeverLogged = accounting.AddedNeverLoggedWith(v.Events, v.scope, v.now, steeringInstalled(), mcpCallsEvidence(v.Events, v.scope, v.now))
	if len(q.AddedNeverLogged) > 0 {
		q.FixedContextOwedBy = accounting.FixedContextOwedBy(v.Events, v.scope, v.now, steeringInstalled())
	}
	wv := accounting.WriterVersionsOf(v.Events, v.now, writerVersion(), compareVersions)
	q.HookWriters = wv.Newest
	q.HookWriterNote = wv.Note()
	if flagged := len(q.AddedNeverLogged) > 0 || wv.Older || wv.Unversioned; flagged {
		m := accounting.MissingCostUpper(v.Events, v.scope, v.now, flagged, missingCostSizes(v.scope, v.now))
		q.MissingCostUpperBytes, q.MissingCostParts, q.MissingCostOlderBytes, q.MissingCostUnsized = m.UpperBytes, m.Parts, m.OlderBytes, m.Unsized
	}
	q.Notes = append(q.Notes, q.AddedNotes()...)
	return q
}

// printNotes prints the check state and partial-read lines under a surface's
// totals.
func (v execView) printNotes(w io.Writer, window string) {
	for _, line := range v.Quality(window).Lines() {
		fmt.Fprintln(w, line)
	}
}

// printReadNote prints only the partial-read line: the report shows the honor
// counts itself.
func (v execView) printReadNote(w io.Writer) {
	if note := accounting.ReadNote(v.Read); note != "" {
		fmt.Fprintln(w, note)
	}
}

// steeringInstalled tells accounting whether a harness has Downshift's steering
// (or a listed skill, agent or command) installed under the user's home: the one disk read the never-logged rule
// needs, kept at the edge. Unknown home reads as not installed.
func steeringInstalled() func(harness string) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return func(harness string) bool {
		return setup.InstalledSteeringBytes(home, harness) > 0 || installedListingBytes(home, harness) > 0
	}
}
