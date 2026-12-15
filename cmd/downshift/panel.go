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
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// rosterSource reads one harness's conversations for the band and pane. A
// harness with a mod API of its own (Claude Code) draws them itself.
type rosterSource struct {
	latest func(now time.Time) string
	read   func(conversation string, now time.Time) (agentpanel.Roster, bool)
}

var rosterSources = map[string]rosterSource{
	"codex": {latest: codex.LatestConversation, read: codex.ReadRoster},
}

type panelFlags struct {
	harness, session    string
	bar, asJSON, stream bool
	all, details, once  bool
	interval            time.Duration
}

// runPanel is `downshift panel`: the band and the pane of the Claude Code mod
// for a harness without a mod API, as text, JSON or a JSON stream.
func runPanel(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var f panelFlags
	fs := flag.NewFlagSet("panel", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&f.harness, "harness", "codex", "whose conversation to show")
	fs.StringVar(&f.session, "session", "", "conversation id (default: CODEX_THREAD_ID, else the latest)")
	fs.BoolVar(&f.bar, "bar", false, "the band only")
	fs.BoolVar(&f.asJSON, "json", false, "the whole view as JSON, once")
	fs.BoolVar(&f.stream, "stream", false, "one JSON view per line read on stdin")
	fs.BoolVar(&f.all, "all", false, "every agent, not only the active ones")
	fs.BoolVar(&f.details, "details", false, "the task list, each agent's models and the Compactor")
	fs.BoolVar(&f.once, "once", false, "print once and exit")
	fs.DurationVar(&f.interval, "interval", 3*time.Second, "redraw interval")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		return 2
	}
	src, ok := rosterSources[f.harness]
	if !ok {
		fmt.Fprintf(stderr, "downshift panel: no panel for %q (Claude Code draws its own: the downshift-agents mod)\n", f.harness)
		return 2
	}
	if f.session == "" {
		f.session = firstEnv("CODEX_THREAD_ID", "CODEX_SESSION_ID")
	}
	switch {
	case f.stream:
		return panelStream(f, src, stdin, stdout)
	case f.asJSON:
		return writeJSONLine(stdout, buildPanelView(f, src, time.Now()))
	}
	for {
		v := buildPanelView(f, src, time.Now())
		text := strings.Join(agentpanel.PaneLines(v, f.all, f.details), "\n")
		if f.bar {
			text = v.BandText
		}
		if f.once {
			fmt.Fprintln(stdout, text)
			return 0
		}
		fmt.Fprint(stdout, "\033[H\033[2J"+text+"\n")
		time.Sleep(max(f.interval, 500*time.Millisecond))
	}
}

func panelStream(f panelFlags, src rosterSource, stdin io.Reader, stdout io.Writer) int {
	in := bufio.NewScanner(stdin)
	for in.Scan() {
		if writeJSONLine(stdout, buildPanelView(f, src, time.Now())) != 0 {
			return 1
		}
	}
	return 0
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

func buildPanelView(f panelFlags, src rosterSource, now time.Time) agentpanel.View {
	sp := agentpanel.Speaker{Lang: agentpanel.Language()}
	conv := f.session
	if conv == "" {
		conv = src.latest(now)
	}
	roster, _ := src.read(conv, now)
	hash := telemetry.HashSessionID(conv)
	snap, reason := panelSnapshot(hash, sp)
	return agentpanel.Build(agentpanel.Input{
		Harness: f.harness, Session: hash, Snap: snap, Reason: reason,
		Roster: roster, Now: now, Lang: sp.Lang, Columns: terminalColumns(),
	})
}

// panelSnapshot is `downshift session --panel` for hash, read in process.
func panelSnapshot(hash string, sp agentpanel.Speaker) (*agentpanel.Snapshot, string) {
	if hash == "" {
		return nil, sp.T("reason.no-counts")
	}
	events, _ := telemetry.ReadEventsTail(telemetry.DefaultTailBytes)
	var out bytes.Buffer
	if code := writePanel(events, hash, panelOptions{}, &out, io.Discard); code != 0 {
		return nil, sp.T("reason.exited", "code", code)
	}
	var snap agentpanel.Snapshot
	if json.Unmarshal(out.Bytes(), &snap) != nil {
		return nil, sp.T("reason.shape")
	}
	return &snap, ""
}

func firstEnv(names ...string) string {
	for _, n := range names {
		if v := strings.TrimSpace(os.Getenv(n)); v != "" {
			return v
		}
	}
	return ""
}

func terminalColumns() int {
	var n int
	if _, err := fmt.Sscan(os.Getenv("COLUMNS"), &n); err == nil && n > 0 {
		return n
	}
	return 100
}
