// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// denyPlan is one harness's outcome; the exported fields are the --json shape.
type denyPlan struct {
	Harness    string          `json:"harness"`
	Scope      string          `json:"scope"`
	Target     string          `json:"target"`
	Sessions   int             `json:"sessions"`
	Candidates []denyCandidate `json:"candidates"`
	MCPServers []mcpLoadRow    `json:"mcp_servers,omitempty"`
	Written    bool            `json:"written"`
	Backup     string          `json:"backup,omitempty"`
	Reason     string          `json:"reason,omitempty"` // why there is nothing to write

	charsPerToken float64
	label         string // target below its base, `/`-separated, for the diff
	before, after []byte
	existed       bool
	bases         []string
	added         int
}

type denyCandidate struct {
	Name          string `json:"name"`
	Chars         int    `json:"chars"`
	Tokens        int    `json:"tokens,omitempty"` // 0 when the ratio is not calibrated
	Sessions      int    `json:"loaded_sessions"`  // sessions that carried it
	AlreadyDenied bool   `json:"already_denied"`
}

// toolDenyHarnesses picks the harnesses that declare a deny switch, a settings
// file for the scope and a readable log. Naming one that has none is an error.
func toolDenyHarnesses(o toolsDenyOptions) ([]core.NamedCaps, int) {
	var out []core.NamedCaps
	known := false
	for _, h := range core.AllHarnessCaps() {
		if o.Harness != "" && h.Harness != o.Harness {
			continue
		}
		known = true
		_, readable := fixedContextReaders[h.Caps.ContextLogFormat]
		if h.Caps.ToolDenyKey == "" || !readable || denyFile(h.Caps, o.Scope) == "" {
			if o.Harness != "" {
				o.errf("not supported on %s with --scope %s: it has no tool deny setting Downshift can write (docs/reference/harness-matrix.md)\n", h.Harness, o.Scope)
				return nil, 2
			}
			continue
		}
		out = append(out, h)
	}
	if !known {
		o.errf("unknown harness: %s\n", o.Harness)
		return nil, 2
	}
	return out, 0
}

func denyFile(c core.HarnessCapabilities, scope string) string {
	if scope == "user" {
		return c.ToolDenyUserFile
	}
	return c.ToolDenyLocalFile
}

// planDeny judges the unused tools from the scope's sessions and merges them
// into the scope's settings file in memory. Scope local counts only sessions
// whose working directory is this one.
func planDeny(o toolsDenyOptions, h core.NamedCaps) (denyPlan, error) {
	p := denyPlan{Harness: h.Harness, Scope: o.Scope, Candidates: []denyCandidate{}}
	base := o.Home
	var keep func(string) bool
	if o.Scope != "user" {
		base, keep = o.Dir, inDir(o.Dir, contextDirReaders[h.Caps.ContextLogFormat])
	}
	p.label = denyFile(h.Caps, o.Scope)
	p.Target = filepath.Join(base, filepath.FromSlash(p.label))
	root := filepath.Join(o.Home, filepath.FromSlash(h.Caps.ContextLogDir))
	ev := collectUnused(h.Harness, root, h.Caps.ToolDenyProtected, fixedContextReaders[h.Caps.ContextLogFormat], keep, o.Budget)
	p.Sessions, p.charsPerToken = ev.sessions, ev.charsPerToken
	switch {
	case ev.truncated:
		// A partial read can call a tool "never called" wrongly: write nothing.
		p.Reason = fmt.Sprintf("read %s before the %ds time budget ran out; nothing is denied from a partial read, run it again",
			plural(ev.read, "session"), int(o.Budget/time.Second))
		return p, nil
	case ev.sessions < unusedToolsMinSessions:
		p.Reason = fmt.Sprintf("%s with tool definitions in the last %d days, fewer than %d; nothing to deny",
			plural(ev.sessions, "session"), fixedContextDays, unusedToolsMinSessions)
		if o.Scope != "user" {
			p.Reason += "; --scope user looks at the sessions of every directory"
		}
		return p, nil
	}
	p.MCPServers = mcpRows(ev, h.Caps)
	cands := ev.cands
	if o.MCP {
		cands = append(cands, unusedServers(ev.mcp, h.Caps)...)
	}
	if len(cands) == 0 {
		p.Reason = fmt.Sprintf("every loaded built-in tool was called in %d sessions; nothing to deny", ev.sessions)
		return p, nil
	}
	p.bases = setup.Options{Home: o.Home, ProjectDir: o.Dir}.LinkBases()
	if err := setup.ErrLinkedPath(p.Target, p.bases...); err != nil {
		return p, err
	}
	before, err := os.ReadFile(p.Target)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return p, err
	}
	p.existed = err == nil
	names := make([]string, len(cands))
	for i, c := range cands {
		names[i] = c.Name
	}
	after, added, present, err := configfile.AppendUnique(before, strings.Split(h.Caps.ToolDenyKey, "."), names)
	if err != nil {
		return p, fmt.Errorf("%s: %w", setup.Display(o.Home, p.Target), err)
	}
	denied := map[string]bool{}
	for _, n := range present {
		denied[n] = true
	}
	for _, c := range cands {
		d := denyCandidate{Name: c.Name, Chars: c.Chars, Sessions: c.Sessions, AlreadyDenied: denied[c.Name]}
		d.Tokens = int(perTurnTokens(c.Chars, p.charsPerToken))
		p.Candidates = append(p.Candidates, d)
	}
	p.before, p.after, p.added = before, after, len(added)
	if p.added == 0 {
		p.Reason = "every tool listed above is already denied; nothing to change"
	}
	return p, nil
}

func showDenyPlan(o toolsDenyOptions, p denyPlan) {
	shown := setup.Display(o.Home, p.Target)
	o.outf("%s (scope %s, %s):\n", p.Harness, p.Scope, plural(p.Sessions, "session"))
	for _, c := range p.Candidates {
		size := perTurnText(c.Chars, int64(c.Tokens))
		mark := ""
		if c.AlreadyDenied {
			mark = "  already denied"
		}
		o.outf("  %-24s %s per turn, loaded in %s%s\n", c.Name, size, plural(c.Sessions, "session"), mark)
	}
	showMCPRows(o, p.MCPServers)
	if p.Reason != "" {
		o.outf("  %s\n", p.Reason)
		return
	}
	verb := "will update"
	if o.DryRun || o.JSON {
		verb = "would update"
	}
	o.outf("%s %s (%s added):\n", verb, shown, plural(p.added, "tool"))
	o.outf("%s\n", configfile.UnifiedDiff(setup.DiffName(p.label, p.existed, "a"), "b/"+p.label, string(p.before), string(p.after)))
}

// writeDenyPlan writes through setup.Write: backup first, atomic write, links
// refused again. A backup goes to the state dir when the file is under home,
// keeping the project tree clean.
func writeDenyPlan(o toolsDenyOptions, p *denyPlan, stamp string) error {
	bak, err := setup.Write(setup.Plan{Path: p.Target, Before: p.before, Existed: p.existed, After: p.after, Bases: p.bases, Loaded: true}, stamp)
	if err != nil {
		return err
	}
	p.Written, p.Backup = true, bak
	shown := setup.Display(o.Home, p.Target)
	if bak != "" {
		o.outf("%s: denied %d tools in %s. To undo, copy %s back over it.\n", p.Harness, p.added, shown, setup.Display(o.Home, bak))
	} else {
		o.outf("%s: created %s with %d denied tools. To undo, delete it.\n", p.Harness, shown, p.added)
	}
	o.outf("Start a new %s session for the change to apply.\n", p.Harness)
	return nil
}
