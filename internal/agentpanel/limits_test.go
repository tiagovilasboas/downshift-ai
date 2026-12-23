// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The panel cleans up exactly as the Claude Code pane does: a limit changed in
// the mod fails here until it is changed in sweep.go too.
func TestLimitsAreTheMods(t *testing.T) {
	hooks := filepath.Join("..", "..", "mods", "downshift-agents", "hooks", "features")
	for _, c := range []struct {
		file, name string
		want       int64
	}{
		{"agents/stale.ts", "STALE_AFTER_MS", StaleAfter.Milliseconds()},
		{"agents/stale.ts", "GONE_AFTER_MS", GoneAfter.Milliseconds()},
		{"agents/roster.ts", "MAX_AGENTS", MaxAgents},
		{"tasks/stale.ts", "TASK_STALE_AFTER_MS", TaskStaleAfter.Milliseconds()},
		{"tasks/board.ts", "MAX_TASKS", MaxTasks},
		{"metrics/agent-row.ts", "MAX_AGENT_ROWS", MaxAgentRows},
	} {
		raw, err := os.ReadFile(filepath.Join(hooks, filepath.FromSlash(c.file)))
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`const ` + c.name + ` = ([0-9_]+)`).FindSubmatch(raw)
		if m == nil {
			t.Errorf("%s: no %s", c.file, c.name)
			continue
		}
		if got := strings.ReplaceAll(string(m[1]), "_", ""); got != fmt.Sprint(c.want) {
			t.Errorf("%s = %s in the mod, %d here", c.name, got, c.want)
		}
	}
}

func TestAgentsPastTheCapDropTheOldestEnded(t *testing.T) {
	var list []Agent
	for i := 0; i < MaxAgents+2; i++ {
		a := agent(Running, time.Second)
		if i == 1 || i == 3 || i == 5 {
			a = agent(Completed, time.Second)
		}
		a.ID = fmt.Sprint(i)
		list = append(list, a)
	}
	got := Sweep(list, now)
	if len(got) != MaxAgents || got[0].ID != "0" || got[1].ID != "2" || got[2].ID != "4" || got[3].ID != "5" {
		t.Errorf("kept %d agents, first %s %s %s %s; want 1 and 3 dropped", len(got), got[0].ID, got[1].ID, got[2].ID, got[3].ID)
	}
}

func TestSilentTaskIsStale(t *testing.T) {
	in := []Task{{Label: "a", Status: Running, Touched: now.Add(-121 * time.Second)}, {Label: "b", Status: Running, Touched: now.Add(-time.Minute)}, {Label: "c", Status: Running, Touched: time.Time{}}, {Label: "d", Status: Completed, Touched: now.Add(-time.Hour)}}
	got := SweepTasks(in, now)
	for i, want := range []string{Stale, Running, Running, Completed} {
		if got[i].Status != want {
			t.Errorf("task %s = %s, want %s", got[i].Label, got[i].Status, want)
		}
	}
	if in[0].Status != Running {
		t.Error("the caller's tasks changed")
	}
}
