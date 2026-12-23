// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/antigravity"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// rosterSource is all a harness adds to the panel: how to read its
// conversations. Its facts (session variables, app tab) are in
// core.HarnessCapabilities.
type rosterSource struct {
	latest func(now time.Time) string
	read   func(conversation string, now time.Time) (agentpanel.Roster, bool)
}

var rosterSources = map[string]rosterSource{
	"antigravity": {antigravity.LatestConversation, antigravity.ReadRoster},
	"claude-code": {claudecode.LatestConversation, claudecode.ReadRoster},
	"codex":       {codex.LatestConversation, codex.ReadRoster},
}

// defaultPanelHarness is shown when the environment does not name exactly one.
const defaultPanelHarness = "codex"

// detectHarness is the one harness whose session variable is set. With none or
// several it is the default, and the line returned says so; several also warns,
// since one harness run inside another leaves both sets of variables.
func detectHarness(stderr io.Writer) (harness, shown string) {
	var found []string
	for _, name := range slices.Sorted(maps.Keys(rosterSources)) {
		if conversationFromEnv(name) != "" {
			found = append(found, name)
		}
	}
	switch len(found) {
	case 1:
		return found[0], ""
	case 0:
		return defaultPanelHarness, "Showing " + defaultPanelHarness + ": no session variable is set (--harness picks another)\n"
	}
	why := "session variables of " + strings.Join(found, " and ") + " are set"
	fmt.Fprintf(stderr, "downshift panel: %s; showing %s (--harness picks another)\n", why, defaultPanelHarness)
	return defaultPanelHarness, "Showing " + defaultPanelHarness + ": " + why + " (--harness picks another)\n"
}

// conversationFromEnv is the conversation the harness says this command runs
// in, "" when it says none.
func conversationFromEnv(harness string) string {
	caps, _ := core.CapsFor(harness)
	for _, name := range caps.ConversationEnvs() {
		if v := strings.TrimSpace(os.Getenv(name)); v != "" {
			return v
		}
	}
	return ""
}
