// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/agents"
	"github.com/tiagovilasboas/downshift-ai/internal/playbook"
)

// The agents and playbooks run inside other people's repositories, so a rule
// that names this project's author would credit them in someone else's work.
func TestAgentsAndPlaybooksNameNoAuthor(t *testing.T) {
	texts := agentTexts(t)
	sets, err := playbook.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sets {
		texts["playbook "+s.ID] = s.Text
	}
	for from, text := range texts {
		if strings.Contains(strings.ToLower(text), "vilas boas") {
			t.Errorf("%s names this project's author", from)
		}
	}
}

// The squads are the agents' domains. Every text that lists them must list all.
func TestSquadListsMatchTheAgents(t *testing.T) {
	domain := regexp.MustCompile(`(?m)^domain: (\S+)$`)
	squads := map[string]bool{}
	for from, text := range agentTexts(t) {
		m := domain.FindStringSubmatch(text)
		if m == nil {
			t.Errorf("%s declares no domain", from)
			continue
		}
		squads[m[1]] = true
	}
	for _, p := range []string{
		"internal/setup/assets/agent-triggers.md",
		"skills/downshift-orchestrator/SKILL.md",
		"README.md",
		"docs/pt-br/README.md",
		"docs/contrib/agent-reference.md",
	} {
		text := repoFile(t, p)
		for s := range squads {
			if !strings.Contains(text, "`"+s+"`") {
				t.Errorf("%s does not list the %q squad", p, s)
			}
		}
	}
}

// A skill that cites a source file sends the agent to it, so it must exist.
func TestSkillsCiteExistingSourceFiles(t *testing.T) {
	source := regexp.MustCompile(`\b(?:internal|cmd)/[\w/.-]+\.go\b`)
	cited := 0
	// Read the folders, not FS: the plugin ships every one, FS only some.
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".md" {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, src := range source.FindAllString(string(b), -1) {
			cited++
			if _, err := os.Stat(filepath.Join("..", filepath.FromSlash(src))); err != nil {
				t.Errorf("%s cites %s, which does not exist", p, src)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if cited == 0 {
		t.Error("no source citation found; the check reads nothing")
	}
}

func agentTexts(t *testing.T) map[string]string {
	t.Helper()
	names, err := fs.Glob(agents.FS, "*.md")
	if err != nil || len(names) == 0 {
		t.Fatalf("no agents embedded (err %v)", err)
	}
	out := map[string]string{}
	for _, n := range names {
		b, err := fs.ReadFile(agents.FS, n)
		if err != nil {
			t.Fatal(err)
		}
		out["agent "+n] = strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	return out
}

func repoFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(p)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
