// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

func TestDesktopStepForEveryCallOfTheFamily(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	read := []string{"agent-desktop", "snapshot", "--app", "Chat"}
	if desktopStep("", read) == nil {
		t.Error("a direct call without a session must get the step, scoped to its directory")
	}
	if desktopStep("abc", []string{"git", "status"}) != nil {
		t.Error("another family must get no delta")
	}
	t.Setenv(desktopDeltaEnv, "0")
	if desktopStep("abc", read) != nil {
		t.Error("the env switch must turn the delta off")
	}
	t.Setenv(desktopDeltaEnv, "")
	if desktopStep("abc", read) == nil {
		t.Error("a session read of agent-desktop must get the step")
	}
}

// A repeat read after a compaction must print the view, not a delta from one
// the agent no longer has: through the hook, from an agent's shell, and from a
// script that cannot tell its session.
func TestDesktopStepStartsOverAfterACompaction(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "compressor", "testdata", "corpus", "agent_desktop_snapshot_chat.txt"))
	if err != nil {
		t.Fatal(err)
	}
	view := compressor.CompressCommandOutput(raw, compressor.FormatAgentDesktop, 0).Output
	hash := strings.Repeat("a", 64)
	for name, c := range map[string]struct{ session, env, rebuilt string }{
		"hook session":        {session: hash, rebuilt: hash},
		"agent's shell":       {env: "thread-1", rebuilt: telemetry.HashSessionID("thread-1")},
		"no session known":    {rebuilt: hash},
		"another one rebuilt": {session: hash},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			t.Setenv(desktopDeltaEnv, "")
			for _, n := range core.AllHarnessCaps() {
				for _, v := range n.Caps.ConversationEnvs() {
					t.Setenv(v, "")
				}
			}
			t.Setenv("OPENCODE_SESSION_ID", c.env)
			argv := []string{"agent-desktop", "snapshot"}
			read := func() string { return string(desktopStep(c.session, argv)(view)) }
			if read() != string(view) {
				t.Fatal("the first read is not the whole view")
			}
			if read() == string(view) {
				t.Fatal("a repeat read is not a delta, so this test proves nothing")
			}
			if c.rebuilt == "" {
				postrun.NoteContextRebuilt(strings.Repeat("b", 64), time.Now())
				if read() == string(view) {
					t.Error("another session's compaction cost a known session its delta")
				}
				return
			}
			postrun.NoteContextRebuilt(c.rebuilt, time.Now())
			if read() != string(view) {
				t.Error("after a compaction the repeat read is still a delta")
			}
		})
	}
}
