// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/contextbudget"
)

func contextBudgetHome(t *testing.T) (home, project string) {
	t.Helper()
	home, project = t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	files := map[string]string{
		filepath.Join(home, ".claude", "CLAUDE.md"):                  "global rules\n@extra.md\n",
		filepath.Join(home, ".claude", "extra.md"):                   strings.Repeat("imported text ", 2000),
		filepath.Join(home, ".claude", "skills", "s1", "SKILL.md"):   "---\nname: s1\ndescription: first skill\n---\nbody never counted",
		filepath.Join(project, "CLAUDE.md"):                          "project rules",
		filepath.Join(project, ".claude", "rules", "always.md"):      "always on",
		filepath.Join(project, ".claude", "agents", "reviewer.md"):   "---\ndescription: reviews code\n---\n",
		filepath.Join(project, ".claude", "commands", "ship.md"):     "---\ndescription: ships it\n---\n",
		filepath.Join(project, ".claude", "rules", "scoped.md"):      "---\npaths: src/**\n---\nscoped",
		filepath.Join(home, ".codex", "AGENTS.md"):                   "codex rules",
		filepath.Join(home, ".config", "opencode", "unrelated.json"): "{}",
	}
	for path, body := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home, project
}

func TestRunContextBudgetJSON(t *testing.T) {
	_, project := contextBudgetHome(t)
	var out, errOut bytes.Buffer
	if code := runContextBudget([]string{"--harness=claude-code", "--project=" + project, "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var doc struct {
		Reports []contextbudget.Report `json:"reports"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil || len(doc.Reports) != 1 {
		t.Fatalf("json = %v, %s", err, out.String())
	}
	counts := map[contextbudget.Category]int{}
	for _, c := range doc.Reports[0].Categories {
		counts[c.Category] = c.Count
	}
	want := map[contextbudget.Category]int{"instructions": 3, "rules": 1, "skills": 1, "agents": 1, "commands": 1}
	for c, n := range want {
		if counts[c] != n {
			t.Fatalf("%s = %d, want %d (all: %v)", c, counts[c], n, counts)
		}
	}
	if strings.Contains(out.String(), "imported text") || strings.Contains(out.String(), "body never counted") {
		t.Fatal("file contents leaked into the report")
	}
}

func TestRunContextBudgetTextFlagsOverBudget(t *testing.T) {
	_, project := contextBudgetHome(t)
	var out, errOut bytes.Buffer
	if code := runContextBudget([]string{"--harness", "claude-code", "--project", project}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	text := out.String()
	for _, want := range []string{"est. tokens", "OVER", "~/.claude/extra.md", "Total:", "1 of 5 categories over budget"} {
		if !strings.Contains(text, want) {
			t.Fatalf("output lacks %q:\n%s", want, text)
		}
	}
}

func TestRunContextBudgetHonoursTheHomeOverride(t *testing.T) {
	_, project := contextBudgetHome(t)
	for harness, v := range map[string][2]string{
		"claude-code": {"CLAUDE_CONFIG_DIR", "CLAUDE.md"},
		"codex":       {"CODEX_HOME", "AGENTS.md"},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, v[1]), []byte("moved rules"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv(v[0], dir)
		var out, errOut bytes.Buffer
		if code := runContextBudget([]string{"--harness", harness, "--project", project}, &out, &errOut); code != 0 {
			t.Fatalf("exit %d: %s", code, errOut.String())
		}
		text := out.String()
		if !strings.Contains(text, filepath.Join(filepath.Base(dir), v[1])) || strings.Contains(text, "~/.c") {
			t.Fatalf("%s: want the files of %s only, got:\n%s", harness, v[0], text)
		}
	}
}

func TestRunContextBudgetPrintsUndeclaredCategoriesAsUnknown(t *testing.T) {
	_, project := contextBudgetHome(t)
	var out, errOut bytes.Buffer
	if code := runContextBudget([]string{"--harness=codex", "--project=" + project}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	// Codex declares instructions and skills only: 5000 + 2000.
	text := out.String()
	if strings.Count(text, "unknown") != 3 || !strings.Contains(text, "budget 7000; 0 of 2 categories over budget") {
		t.Fatalf("want 3 unknown categories left out of the total:\n%s", text)
	}
	out.Reset()
	if code := runContextBudget([]string{"--harness=codex", "--project=" + project, "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var doc struct{ Reports []contextbudget.Report }
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil || len(doc.Reports) != 1 || doc.Reports[0].Budget != 7000 {
		t.Fatalf("json = %v, %s", err, out.String())
	}
	for _, c := range doc.Reports[0].Categories {
		if want := c.Category != "instructions" && c.Category != "skills"; c.Unknown != want {
			t.Fatalf("%s unknown = %v, want %v", c.Category, c.Unknown, want)
		}
	}
}

// An explicit --harness with nothing on disk still gets its report.
func TestRunContextBudgetExplicitHarnessWithNoFiles(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	if err := os.Mkdir(filepath.Join(project, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := runContextBudget([]string{"--harness=claude-code", "--project=" + project}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "Fixed context per session: claude-code") {
		t.Fatalf("exit %d, out %q, stderr %q", code, out.String(), errOut.String())
	}
}

func TestRunContextBudgetUnknownHarness(t *testing.T) {
	contextBudgetHome(t)
	var out, errOut bytes.Buffer
	if code := runContextBudget([]string{"--harness=nope"}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "known:") {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}
}

// "." has no parent to walk: the project is made absolute before the look-up.
func TestRunContextBudgetRelativeProject(t *testing.T) {
	_, project := contextBudgetHome(t)
	sub := filepath.Join(project, "a", "b")
	for _, dir := range []string{sub, filepath.Join(project, ".git")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(project, "a", "CLAUDE.md"), []byte("rules above the working directory\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	read := func(p string) string {
		var out, errOut bytes.Buffer
		if code := runContextBudget([]string{"--harness=claude-code", "--project=" + p, "--json"}, &out, &errOut); code != 0 {
			t.Fatalf("exit %d: %s", code, errOut.String())
		}
		return out.String()
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if rel, abs := read("."), read(wd); rel != abs {
		t.Fatalf("--project=. differs from the same directory given in full:\n%s\n%s", rel, abs)
	}
}

func TestRunContextBudgetUnexpectedArg(t *testing.T) {
	contextBudgetHome(t)
	var out, errOut bytes.Buffer
	code := runContextBudget([]string{"antigravity"}, &out, &errOut)
	if code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), `unexpected argument "antigravity" (use --harness=antigravity)`) {
		t.Fatalf("exit %d, out %q, stderr %q", code, out.String(), errOut.String())
	}
}

func TestRunContextBudgetInvalidProject(t *testing.T) {
	home, _ := contextBudgetHome(t)
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	notDir := filepath.Join(home, "file.txt")
	if err := os.WriteFile(notDir, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{missing, notDir} {
		var out, errOut bytes.Buffer
		code := runContextBudget([]string{"--harness=claude-code", "--project=" + p}, &out, &errOut)
		if code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "invalid --project") {
			t.Fatalf("--project=%s: exit %d, out %q, stderr %q", p, code, out.String(), errOut.String())
		}
	}
}
