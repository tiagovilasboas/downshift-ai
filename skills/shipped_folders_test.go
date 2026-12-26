// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// contributorOnly matches a skill that says it is only for this repository.
var contributorOnly = regexp.MustCompile(`(?i)contributor-only|downshift repo only|does not ship`)

// The Claude Code plugin ships every folder here, embedded or not. A skill for
// working on Downshift itself belongs in .claude/skills.
func TestEveryFolderIsAUserSkill(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("*/SKILL.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no skills found: %v", err)
	}
	for _, f := range files {
		name := filepath.Dir(f)
		body, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := contributorOnly.Find(body); m != nil {
			t.Errorf("%s says %q but the plugin ships it; move it to .claude/skills", name, m)
		}
		if !strings.Contains(string(readme), "| `"+name+"` |") {
			t.Errorf("%s ships to users but has no row in the skills/README.md table", name)
		}
	}
}
