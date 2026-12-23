// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"slices"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

func TestPanelRegistryAgreesWithCapabilities(t *testing.T) {
	for name := range rosterSources {
		if _, ok := core.CapsFor(name); !ok {
			t.Errorf("%s has a reader but no capabilities", name)
		}
	}
	for _, h := range core.AllHarnessCaps() {
		if h.Caps.MCPTab == "" {
			continue
		}
		if _, ok := rosterSources[h.Harness]; !ok || h.Caps.MCPThreadMeta == "" {
			t.Errorf("%s offers a tab without a reader or a thread key", h.Harness)
		}
	}
	for name, want := range map[string][]string{
		"codex":       {"CODEX_THREAD_ID", "CODEX_SESSION_ID"},
		"claude-code": {"CLAUDE_CODE_SESSION_ID"},
		"antigravity": nil,
	} {
		caps, _ := core.CapsFor(name)
		if got := caps.ConversationEnvs(); !slices.Equal(got, want) {
			t.Errorf("%s: envs = %v, want %v", name, got, want)
		}
	}
}
