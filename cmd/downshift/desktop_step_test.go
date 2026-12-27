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
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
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
// the agent no longer has.
func TestDesktopStepStartsOverAfterACompaction(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	t.Setenv(desktopDeltaEnv, "")
	session, argv := strings.Repeat("a", 64), []string{"agent-desktop", "snapshot"}
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "compressor", "testdata", "corpus", "agent_desktop_snapshot_chat.txt"))
	if err != nil {
		t.Fatal(err)
	}
	view := compressor.CompressCommandOutput(raw, compressor.FormatAgentDesktop, 0).Output
	read := func() string { return string(desktopStep(session, argv)(view)) }
	if read() != string(view) {
		t.Fatal("the first read is not the whole view")
	}
	if read() == string(view) {
		t.Fatal("a repeat read is not a delta, so this test proves nothing")
	}
	postrun.NoteContextRebuilt(session, time.Now())
	if read() != string(view) {
		t.Error("after a compaction the repeat read is still a delta")
	}
}
