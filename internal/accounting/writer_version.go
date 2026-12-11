// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// WriterWindow is how far back hook-written rows count as "recent".
const WriterWindow = 24 * time.Hour

// Classes of hook-written rows in WriterVersions.Newest.
const (
	writerClassHook  = "hook"
	writerClassPost  = "post_tool_use"
	writerClassAdded = "added"
)

// WriterVersions is what the recent hook-written rows say about the binary
// that wrote them.
type WriterVersions struct {
	// Newest is the newest writer version seen per entry class ("hook",
	// "post_tool_use", "added"); "" when the class has rows but none carries a
	// version. Classes without recent rows are absent.
	Newest map[string]string
	// Hook is the newest version over all classes ("" when none is known).
	Hook string
	// Current is the reporting binary's version.
	Current string
	// Older: the newest hook version is below Current.
	Older bool
	// Unversioned: recent hook rows exist, none carries a version, and Current
	// has one.
	Unversioned bool
}

func writerClassOf(ev execwrap.Event) string {
	switch {
	case ev.Entry == execwrap.EntryHook:
		return writerClassHook
	case ev.Entry == "post_tool_use":
		return writerClassPost
	case strings.HasPrefix(ev.Entry, "added_"):
		return writerClassAdded
	}
	return ""
}

// WriterVersionsOf inspects the hook-written rows of the last WriterWindow.
// current is the reporting binary's version ("" or "dev" for a dev build: no
// verdict). cmp orders two versions and reports false when either is not one.
// Pure: no clock, no I/O.
func WriterVersionsOf(evs []execwrap.Event, now time.Time, current string, cmp func(a, b string) (int, bool)) WriterVersions {
	if current == "dev" {
		current = ""
	}
	w := WriterVersions{Current: current}
	since := now.Add(-WriterWindow)
	for _, ev := range evs {
		class := writerClassOf(ev)
		if class == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339, ev.TS)
		if err != nil || t.Before(since) || t.After(now) {
			continue
		}
		if w.Newest == nil {
			w.Newest = map[string]string{}
		}
		seen, had := w.Newest[class]
		if !had {
			w.Newest[class] = ""
		}
		if ev.Writer != "" && (seen == "" || newerVersion(ev.Writer, seen, cmp)) {
			w.Newest[class] = ev.Writer
		}
	}
	for _, v := range w.Newest {
		if v != "" && (w.Hook == "" || newerVersion(v, w.Hook, cmp)) {
			w.Hook = v
		}
	}
	if len(w.Newest) == 0 || current == "" {
		return w
	}
	if w.Hook == "" {
		w.Unversioned = true
		return w
	}
	if c, ok := cmp(w.Hook, current); ok && c < 0 {
		w.Older = true
	}
	return w
}

func newerVersion(a, b string, cmp func(a, b string) (int, bool)) bool {
	c, ok := cmp(a, b)
	return ok && c > 0
}

// Note is the one sentence every surface prints, or "" when nothing is amiss.
func (w WriterVersions) Note() string {
	const fix = " Costs logged only by newer versions are missing until the hooks run the new binary: run `downshift update`, then start a new session."
	switch {
	case w.Older:
		return "Hooks last wrote rows with Downshift " + w.Hook + "; this report is " + w.Current + "." + fix
	case w.Unversioned:
		return "Hook rows from the last 24 hours carry no Downshift version (an older binary wrote them); this report is " + w.Current + "." + fix
	}
	return ""
}
