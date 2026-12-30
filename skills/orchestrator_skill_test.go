// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"strings"
	"testing"
)

// The orchestrator skill must name the four MCP tools and the shell fallback,
// or the lead session never learns to call them.
func TestOrchestratorSkillNamesTheMCPTools(t *testing.T) {
	b, err := FS.ReadFile(Orchestrator + "/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{"`providers`", "`apply`", "`playbook`", "`status`", "downshift models available", "[tier=small]"} {
		if !strings.Contains(text, want) {
			t.Errorf("orchestrator skill lacks %s", want)
		}
	}
	if strings.Contains(text, "$") {
		t.Errorf("orchestrator skill must keep accounting in tokens, found a dollar sign")
	}
}

// The bulk-read rule must keep its limits with it: without them the lead would
// delegate short reads, edits and debugging, which costs more than it saves.
func TestOrchestratorBulkReadRuleKeepsItsLimits(t *testing.T) {
	b, err := FS.ReadFile(Orchestrator + "/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{
		"**Bulk reads:**", "downshift ask --question", "`researcher` (small)", "2,000 lines in total", "that you will not edit", "many turns still ahead", "never file bodies",
		"**Pattern code:**", "reference file", "downshift write --task", "run its check",
		"**Keep in the lead:** debugging", "read the exact range before you edit it",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("orchestrator skill lacks %q", want)
		}
	}
}

// Harnesses pick a skill from its description alone; a `triggers:` key is
// ignored. The description must name the activation phrases users type, both
// spaced and hyphenated, with and without accents.
func TestOrchestratorDescriptionNamesTheTriggers(t *testing.T) {
	desc := skillDescription(t, Orchestrator)
	for _, want := range []string{
		"downshift full power", "full power", "full-power",
		"potência total", "potencia-total",
		"downshift shift <squad>",
	} {
		if !strings.Contains(desc, want) {
			t.Errorf("orchestrator description lacks %q", want)
		}
	}
	// Ordinary words must not start a squad on their own, and the aliases
	// retired on 2026-12-27 stay out: each extra phrase is one more way to
	// start a squad by accident.
	for _, gone := range []string{`"squad"`, `"time"`, `"convoca"`, "squad <", "time <", "convoca", "força total", "forca-total", "full force", "full-force"} {
		if strings.Contains(desc, gone) {
			t.Errorf("orchestrator description has the retired trigger %s", gone)
		}
	}
}

// Keep the consolidated orchestrator playbook lean and self-contained.
func TestOrchestratorSkillIsConciseAndSelfContained(t *testing.T) {
	b, err := FS.ReadFile(Orchestrator + "/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	lines := strings.Count(text, "\n")
	if lines > 100 {
		t.Errorf("orchestrator skill has %d lines, want <= 100", lines)
	}
	if strings.Contains(text, "agents/config.toml") {
		t.Errorf("orchestrator skill must not reference agents/config.toml")
	}
}

func skillDescription(t *testing.T, skill string) string {
	t.Helper()
	b, err := FS.ReadFile(skill + "/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(line, "description: "); ok {
			return rest
		}
	}
	t.Fatalf("%s has no description line", skill)
	return ""
}
