// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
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
