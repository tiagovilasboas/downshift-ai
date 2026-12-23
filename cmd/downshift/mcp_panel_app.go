// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/mcp/transport"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

//go:embed panel_tab.html
var panelTabShell string

// panelTabScript is the Claude Code pane bundled for the page (web/panel).
//
//go:embed panel_tab.gen.js
var panelTabScript string

// panelTabHTML is the page as one self-contained file.
var panelTabHTML = strings.Replace(panelTabShell, "/*panel*/", panelTabScript, 1)

//go:embed panel_tab.svg
var panelTabIcon string

// panelApp is `downshift panel` as a tab of the client's own window, for the
// harnesses whose app opens one (HarnessCapabilities.MCPTab) and whose
// conversations the panel can read.
func panelApp(watch *binaryWatch) *transport.App {
	var mu sync.Mutex // a tab per conversation can ask at the same time
	return &transport.App{
		Tool: "panel", Title: "Downshift", URI: "ui://downshift/panel.html", HTML: panelTabHTML, IconSVG: panelTabIcon,
		Offer: func(client string) bool { return tabHarness(client) != "" },
		View: func(client string, meta map[string]any) any {
			mu.Lock()
			defer mu.Unlock()
			h := tabHarness(client)
			caps, _ := core.CapsFor(h)
			thread, _ := meta[caps.MCPThreadMeta].(string) // "": the tab says it has none
			return map[string]any{"view": buildPanelView(panelFlags{harness: h, session: thread, tab: true, state: true}, rosterSources[h], time.Now(), watch.check())}
		},
	}
}

// tabHarness is the harness behind an MCP client whose app can show the tab,
// "" for every other client.
func tabHarness(client string) string {
	h, _ := mcpAddedOwner(client, func(string) string { return "" })
	caps, _ := core.CapsFor(h)
	if _, ok := rosterSources[h]; !ok || caps.MCPTab == "" {
		return ""
	}
	return h
}

// announceTab tells where the tab is after a setup that registers the MCP
// server. Setup cannot pin it: the pins are the app's own private state.
func announceTab(o setup.Options, targets []setup.Target) {
	if !o.Mcp {
		return
	}
	for _, h := range core.AllHarnessCaps() {
		if h.Caps.MCPTab == "" || !slices.ContainsFunc(targets, func(t setup.Target) bool { return t.Name == h.Harness }) {
			continue
		}
		fmt.Fprintf(o.Out, "\n%s: %s\n", h.Harness, h.Caps.MCPTab)
	}
}
