// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"strings"
	"testing"
	"time"
)

// The state carries the panel keys the mod reads and nothing else, and is only
// built for a reader that asks.
func TestBuildPaneState(t *testing.T) {
	now := time.Unix(1000, 0)
	in := Input{
		Harness: "codex", Now: now, Lang: "en",
		Snap: &Snapshot{Raw: []byte(`{"switched":1,"held":0,"report":{"x":1},"data_quality":{},"latest":"v9"}`)},
		Roster: Roster{Conversation: "conv-1", RootModel: "claude-root", Agents: []Agent{
			{ID: "a", Parent: "conv-1", Status: Completed, Started: now.Add(-time.Minute), Ended: now},
			{ID: "b", Parent: "a", Status: "interrupted", Model: "unknown"},
		}, Tasks: []Task{{Label: "step\x1b", Status: Running}}},
	}
	if Build(in).State != nil {
		t.Fatal("state built without being asked for")
	}
	in.WithState = true
	s := Build(in).State
	if got := string(s.Panel); got != `{"held":0,"switched":1}` {
		t.Fatalf("panel %s", got)
	}
	a, b := s.Agents[0], s.Agents[1]
	if a.ParentID != "" || a.Type != "agent" || a.ParentModel != "claude-root" || a.EndedAt-a.StartedAt != 60000 {
		t.Fatalf("first agent %+v", a)
	}
	if b.ParentID != "a" || b.Status != Cancelled || b.EffectiveModel != "" || b.EndedAt != b.StartedAt {
		t.Fatalf("second agent %+v", b)
	}
	if s.Board.Source != "plan" || strings.ContainsRune(s.Board.Tasks[0].Subject, 0x1b) {
		t.Fatalf("board %+v", s.Board)
	}
}
