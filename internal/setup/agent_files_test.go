// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"os"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
)

func TestSetupTierAgents(t *testing.T) {
	for _, tg := range Targets {
		if tg.Agents == nil {
			continue
		}
		t.Run(tg.Name, func(t *testing.T) {
			e := newSetupEnv(t, tg.ConfigDir)
			own, other := tg.Agents.dest(tg.Agents.List[0]), tg.Agents.dest(tg.Agents.List[1])
			e.write(other, "my own agent\n")
			e.run("--dry-run")
			if _, err := os.Stat(e.path(own)); err == nil {
				t.Fatal("dry run wrote an agent")
			}
			if code, out, errOut := e.run("--yes"); code != 0 || !strings.Contains(out, "was not written by downshift setup") {
				t.Fatalf("exit %d\n%s%s", code, out, errOut)
			}
			got := e.read(own)
			if !strings.HasPrefix(got, "---\n") || !strings.Contains(got, "\nsubagent: true\n") || strings.Contains(got, "tools:") {
				t.Errorf("agent file:\n%s", got)
			}
			if e.read(other) != "my own agent\n" {
				t.Error("a user's own agent was overwritten")
			}
			if code, out, errOut := e.run("--undo", "--yes"); code != 0 {
				t.Fatalf("undo exit %d\n%s%s", code, out, errOut)
			}
			if _, err := os.Stat(e.path(own)); !os.IsNotExist(err) {
				t.Errorf("undo left the agent: %v", err)
			}
			if e.read(other) != "my own agent\n" {
				t.Error("undo touched the user's agent")
			}
		})
	}
}

// Every agent's tier alias is a model the catalog knows for that harness.
func TestTierAgentModelsAreInCatalog(t *testing.T) {
	cat := catalog.Load()
	for _, tg := range Targets {
		if tg.Agents == nil {
			continue
		}
		for _, g := range tg.Agents.List {
			if _, ok := cat.EntryFor(tg.Name, g.Model); !ok {
				t.Errorf("%s: %s: model %q is not in the catalog", tg.Name, g.Name, g.Model)
			}
		}
	}
}
