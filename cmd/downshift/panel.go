// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
	"github.com/tiagovilasboas/downshift-ai/internal/contextpeak"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

type panelFlags struct {
	harness, session    string
	bar, asJSON, stream bool
	all, details, once  bool
	tab                 bool // a tab of the harness's app, which owns this process
	pinned              bool // --session named the conversation
	state               bool // the reader is a page that runs the pane: add View.State
	interval            time.Duration
}

// runPanel is `downshift panel`: the band and the pane of the Claude Code mod
// outside it, as text, JSON or a JSON stream.
func runPanel(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var f panelFlags
	fs := flag.NewFlagSet("panel", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var web bool
	var port int
	fs.StringVar(&f.harness, "harness", "", "whose conversation to show (default: the one whose session variable is set, else codex)")
	fs.StringVar(&f.session, "session", "", "conversation id (default: the harness's session variable, else the latest)")
	fs.BoolVar(&web, "web", false, "serve the pane to a browser on this machine")
	fs.IntVar(&port, "port", 0, "port for --web (default: a free one)")
	fs.BoolVar(&f.bar, "bar", false, "the band only")
	fs.BoolVar(&f.asJSON, "json", false, "the whole view as JSON, once")
	fs.BoolVar(&f.stream, "stream", false, "one JSON view per line read on stdin")
	fs.BoolVar(&f.all, "all", false, "every agent, not only the active ones")
	fs.BoolVar(&f.details, "details", false, "the task list, each agent's models and the Compactor")
	fs.BoolVar(&f.once, "once", false, "print once and exit")
	fs.DurationVar(&f.interval, "interval", 3*time.Second, "redraw interval")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "downshift panel: unexpected argument %q (use --harness=%s)\n", fs.Arg(0), fs.Arg(0))
		return 2
	}
	if web && (f.bar || f.asJSON || f.stream || f.once) {
		fmt.Fprintln(stderr, "downshift panel: --web takes no --bar, --json, --stream or --once")
		return 2
	}
	var shown string // says which harness is shown when nothing named one
	if f.harness == "" {
		f.harness, shown = detectHarness(stderr)
	}
	src, ok := rosterSources[f.harness]
	if !ok {
		fmt.Fprintf(stderr, "downshift panel: no panel for %q (use %s)\n", f.harness, strings.Join(slices.Sorted(maps.Keys(rosterSources)), ", "))
		return 2
	}
	f.pinned = f.session != ""
	if !f.pinned {
		f.session = conversationFromEnv(f.harness)
	}
	switch {
	case web:
		return panelServe(f, port, stdout, stderr)
	case f.stream:
		return panelStream(f, src, newBinaryWatch(launchPath()), stdin, stdout)
	case f.asJSON:
		return writeJSONLine(stdout, buildPanelView(f, src, time.Now(), binaryChange{}))
	}
	watch := newBinaryWatch(launchPath())
	for {
		change := watch.check()
		v := buildPanelView(f, src, time.Now(), change)
		text := shown + strings.Join(agentpanel.PaneLines(v, f.all, f.details), "\n")
		if f.bar {
			text = v.BandText
			if change != (binaryChange{}) && v.Notice != nil {
				text += "\n" + *v.Notice
			}
		}
		if f.once {
			fmt.Fprintln(stdout, text)
			return 0
		}
		fmt.Fprint(stdout, "\033[H\033[2J"+text+"\n")
		time.Sleep(max(f.interval, 500*time.Millisecond))
	}
}

// panelStream draws one view per stdin line. A line of any length counts as
// one: a bufio.Scanner would stop the stream at its first line over 64 KiB.
//
// The stream ends after its answer when an update replaced the binary: the
// reader starts the installed one for its next frame, so its view never stays
// on the version it was opened with.
func panelStream(f panelFlags, src rosterSource, watch *binaryWatch, stdin io.Reader, stdout io.Writer) int {
	in := bufio.NewReader(stdin)
	partial := false
	for {
		line, err := in.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			partial = true
			continue
		}
		if err != nil && len(line) == 0 && !partial {
			return 0
		}
		partial = false
		change := watch.check()
		if writeJSONLine(stdout, buildPanelView(f, src, time.Now(), change)) != 0 {
			return 1
		}
		if err != nil || change.Replaced {
			return 0
		}
	}
}

func writeJSONLine(w io.Writer, v any) int {
	raw, err := json.Marshal(v)
	if err != nil {
		return 1
	}
	_, err = fmt.Fprintln(w, string(raw))
	if err != nil {
		return 1
	}
	return 0
}

// buildPanelView is one frame. With a changed binary the release notice is left
// out: it compares a version that is no longer the installed one.
func buildPanelView(f panelFlags, src rosterSource, now time.Time, change binaryChange) agentpanel.View {
	sp := agentpanel.Speaker{Lang: agentpanel.Language()}
	conv := f.session
	if conv == "" && !f.tab { // a tab never shows another conversation
		conv = src.latest(now)
	}
	roster, _ := src.read(conv, now)
	hash := telemetry.HashSessionID(conv)
	snap, reason := panelSnapshot(hash, sp)
	if conv == "" && f.tab {
		reason = sp.T("reason.no-conversation")
	}
	if snap != nil && change != (binaryChange{}) {
		snap.Latest, snap.UpdateAvailable = "", false
	}
	notice := change.notice(sp, telemetryVersion(), f.tab)
	if f.stream && change.Replaced {
		notice = "" // the stream moves to the installed binary by itself
	}
	return agentpanel.Build(agentpanel.Input{
		ContextThreshold: contextpeak.Threshold(),
		Harness:          f.harness, Session: hash, Snap: snap, Reason: reason,
		Roster: roster, Now: now, Lang: sp.Lang, Columns: terminalColumns(),
		Notice: notice, WithState: f.state,
	})
}

// panelReportTTL is how long the refreshed view reuses the 30-day report
// (whole logs, readExecView, the update notice): every redraw re-reads only
// the session tail.
const panelReportTTL = time.Minute

var (
	panelWrite = writePanel // a seam for tests
	panelNow   = time.Now
	reportMu   sync.Mutex
	reportAt   time.Time
	reportHash string
	reportRaw  map[string]json.RawMessage
)

// panelSnapshot is `downshift session --panel` for hash, read in process: the
// session view fresh on each call, the report fields from a copy at most
// panelReportTTL old.
func panelSnapshot(hash string, sp agentpanel.Speaker) (*agentpanel.Snapshot, string) {
	if hash == "" {
		return nil, sp.T("reason.no-counts")
	}
	events, _ := telemetry.ReadEventsTail(telemetry.DefaultTailBytes)
	var out bytes.Buffer
	if code := panelWrite(events, hash, panelOptions{NoReport: true}, &out, io.Discard); code != 0 {
		return nil, sp.T("reason.exited", "code", code)
	}
	var fresh map[string]json.RawMessage
	if json.Unmarshal(out.Bytes(), &fresh) != nil {
		return nil, sp.T("reason.shape")
	}
	merged := map[string]json.RawMessage{}
	for k, v := range panelReport(events, hash) {
		merged[k] = v
	}
	for k, v := range fresh {
		merged[k] = v
	}
	raw, _ := json.Marshal(merged)
	var snap agentpanel.Snapshot
	if json.Unmarshal(raw, &snap) != nil {
		return nil, sp.T("reason.shape")
	}
	snap.Raw = raw
	return &snap, ""
}

// panelReport is the full panel for hash, rebuilt at most once per
// panelReportTTL; nil when it cannot be built (also kept for the TTL).
func panelReport(events []telemetry.Event, hash string) map[string]json.RawMessage {
	reportMu.Lock()
	defer reportMu.Unlock()
	now := panelNow()
	if !reportAt.IsZero() && reportHash == hash && now.Sub(reportAt) < panelReportTTL {
		return reportRaw
	}
	var out bytes.Buffer
	var full map[string]json.RawMessage
	if panelWrite(events, hash, panelOptions{}, &out, io.Discard) != 0 || json.Unmarshal(out.Bytes(), &full) != nil {
		full = nil
	}
	reportAt, reportHash, reportRaw = now, hash, full
	return full
}

func terminalColumns() int {
	var n int
	if _, err := fmt.Sscan(os.Getenv("COLUMNS"), &n); err == nil && n > 0 {
		return n
	}
	return 100
}
