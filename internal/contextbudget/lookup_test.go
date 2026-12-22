// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

func scanHarness(t *testing.T, harness string, o Options) Report {
	t.Helper()
	files, ok := core.ContextFilesFor(harness)
	if !ok {
		t.Fatalf("%s ContextFiles missing", harness)
	}
	return Scan(harness, files, o)
}

// want compares the sum of a category with the listed texts.
func want(t *testing.T, r Report, c Category, texts ...string) {
	t.Helper()
	n := int64(len(strings.Join(texts, "")))
	if got := category(r, c); got.Count != len(texts) || got.Bytes != n {
		t.Errorf("%s = %d items, %d bytes; want %d items, %d bytes (%v)", c, got.Count, got.Bytes, len(texts), n, got.Largest)
	}
}

func gitRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestImportTargets(t *testing.T) {
	for in, target := range map[string]string{
		"@~/.claude/a.md":             "~/.claude/a.md",
		"see @.claude/c.md.":          ".claude/c.md",
		"@./.claude/z.md":             "./.claude/z.md",
		"@../../up.md":                "../../up.md",
		"(@/abs/x.md)":                "/abs/x.md",
		"@C:/Users/me/x.md":           "C:/Users/me/x.md",
		"mail me@example.com":         "",
		"`@~/.claude/a.md`":           "",
		"`see @.claude/c.md now`":     "",
		"```\n@.claude/c.md\n```":     "",
		"and so on @... or @. or @..": "",
	} {
		var wantList []string
		if target != "" {
			wantList = []string{target}
		}
		if got := importTargets([]byte(in)); !slices.Equal(got, wantList) {
			t.Errorf("importTargets(%q) = %q, want %q", in, got, wantList)
		}
	}
}

func TestImportsOfDotDirectoriesAndAbsolutePaths(t *testing.T) {
	home, project, other := t.TempDir(), t.TempDir(), t.TempDir()
	write(t, filepath.Join(home, ".claude", "a.md"), "aa")
	write(t, filepath.Join(project, ".claude", "c.md"), "ccc")
	write(t, filepath.Join(project, ".claude", "z.md"), "zzzz")
	write(t, filepath.Join(project, "types", "node", "index.md"), "a package, not a file")
	body := "@~/.claude/a.md\n@.claude/c.md\n@./.claude/z.md\nuses @types/node, mail x@example.com\n"
	texts := []string{"aa", "ccc", "zzzz"}
	if runtime.GOOS != "windows" || len(filepath.VolumeName(other)) == 2 {
		write(t, filepath.Join(other, "x.md"), "absolute")
		body += "@" + filepath.ToSlash(filepath.Join(other, "x.md")) + "\n"
		texts = append(texts, "absolute")
	}
	write(t, filepath.Join(project, "CLAUDE.md"), body)
	want(t, scanHarness(t, "claude-code", Options{Home: home, Project: project}), CatInstructions, append(texts, body)...)
}

func TestImportsStopAfterFourHops(t *testing.T) {
	project := t.TempDir()
	write(t, filepath.Join(project, "CLAUDE.md"), "@h1.md")
	for i, next := range []string{"@h2.md", "@h3.md", "@h4.md", "@h5.md", "fifth hop"} {
		write(t, filepath.Join(project, "h"+string(rune('1'+i))+".md"), next)
	}
	r := scanHarness(t, "claude-code", Options{Project: project})
	want(t, r, CatInstructions, "@h1.md", "@h2.md", "@h3.md", "@h4.md", "@h5.md")
}

// From a subdirectory: listings come from the repository, instructions and
// rules from every directory above, and a home above the project counts once.
func TestClaudeCodeLooksAboveTheProject(t *testing.T) {
	home := t.TempDir()
	repo := filepath.Join(home, "work", "repo")
	sub := filepath.Join(repo, "pkg", "api")
	gitRepo(t, repo)
	write(t, filepath.Join(sub, "main.go"), "package api")
	write(t, filepath.Join(home, ".claude", "CLAUDE.md"), "user")
	write(t, filepath.Join(home, ".claude", "rules", "r.md"), "user rule")
	write(t, filepath.Join(home, ".claude", "skills", "u", "SKILL.md"), "---\ndescription: user skill\n---\n")
	write(t, filepath.Join(home, "work", "CLAUDE.md"), "above the repo")
	write(t, filepath.Join(home, "work", ".claude", "rules", "w.md"), "rule above")
	write(t, filepath.Join(home, "work", ".claude", "skills", "w", "SKILL.md"), "---\ndescription: outside the repo\n---\n")
	write(t, filepath.Join(repo, "CLAUDE.md"), "repo")
	write(t, filepath.Join(repo, ".claude", "rules", "r.md"), "repo rule")
	write(t, filepath.Join(repo, ".claude", "skills", "s", "SKILL.md"), "---\ndescription: skill\n---\n")
	write(t, filepath.Join(repo, ".claude", "agents", "a.md"), "---\ndescription: agent\n---\n")
	write(t, filepath.Join(repo, ".claude", "commands", "c.md"), "---\ndescription: command\n---\n")
	r := scanHarness(t, "claude-code", Options{Home: home, Project: sub})
	want(t, r, CatInstructions, "user", "above the repo", "repo")
	want(t, r, CatRules, "user rule", "rule above", "repo rule")
	want(t, r, CatSkills, "u"+"user skill", "s"+"skill")
	want(t, r, CatAgents, "a"+"agent")
	want(t, r, CatCommands, "c"+"command")
}

func TestCodexStopsAtTheRepositoryRoot(t *testing.T) {
	top := t.TempDir()
	repo := filepath.Join(top, "repo")
	gitRepo(t, repo)
	write(t, filepath.Join(top, "AGENTS.md"), "above the repo")
	write(t, filepath.Join(repo, "AGENTS.md"), "repo")
	write(t, filepath.Join(repo, "sub", "AGENTS.md"), "sub")
	want(t, scanHarness(t, "codex", Options{Project: filepath.Join(repo, "sub")}), CatInstructions, "repo", "sub")
}

// Without a .git anywhere: a harness that reads every parent still does, one
// that stops at the repository root reads the project directory only.
func TestParentsOfAProjectOutsideARepository(t *testing.T) {
	top := t.TempDir()
	project := filepath.Join(top, "project")
	for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
		write(t, filepath.Join(top, name), "parent")
		write(t, filepath.Join(project, name), "project "+name)
	}
	write(t, filepath.Join(top, ".claude", "rules", "r.md"), "parent rule")
	write(t, filepath.Join(top, ".claude", "agents", "a.md"), "---\ndescription: parent agent\n---\n")
	r := scanHarness(t, "claude-code", Options{Project: project})
	want(t, r, CatInstructions, "parent", "project CLAUDE.md")
	want(t, r, CatRules, "parent rule")
	want(t, r, CatAgents)
	want(t, scanHarness(t, "codex", Options{Project: project}), CatInstructions, "project AGENTS.md")
}

// A file reached by its own path and through a symlink counts once.
func TestSymlinkToACountedFileCountsOnce(t *testing.T) {
	home := t.TempDir()
	write(t, filepath.Join(home, "a.md"), "rules")
	if err := os.Symlink(filepath.Join(home, "a.md"), filepath.Join(home, "link.md")); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	files := core.ContextFiles{HomeInstructions: [][]string{{"a.md"}, {"link.md"}}}
	want(t, Scan("h", files, Options{Home: home}), CatInstructions, "rules")
}

func TestNestedCommandsAndAgents(t *testing.T) {
	project := t.TempDir()
	cmds := filepath.Join(project, ".claude", "commands")
	write(t, filepath.Join(cmds, "front", "ship.md"), "---\ndescription: ships\n---\n")
	write(t, filepath.Join(cmds, "a", "b", "c", "d", "e", "deep.md"), "---\ndescription: past the bound\n---\n")
	write(t, filepath.Join(project, ".claude", "agents", "review", "sec.md"), "---\nname: sec\ndescription: reviews\n---\n")
	r := scanHarness(t, "claude-code", Options{Project: project})
	want(t, r, CatCommands, "front:ship"+"ships")
	want(t, r, CatAgents, "sec"+"reviews")
}

func TestCursorRuleActivation(t *testing.T) {
	project := t.TempDir()
	always := "---\ndescription: d\nglobs: \"*.ts\"\nalwaysApply: true\n---\nwhole body"
	for name, body := range map[string]string{
		"always.mdc":  always,
		"globs.mdc":   "---\ndescription: attached\nglobs: \"*.ts\"\nalwaysApply: false\n---\nbody",
		"agent.mdc":   "---\ndescription: listed only\nglobs:\nalwaysApply: false\n---\nbody",
		"manual.mdc":  "---\nalwaysApply: false\n---\nbody",
		"nofront.mdc": "no frontmatter",
		"plain.md":    "ignored by Cursor",
	} {
		write(t, filepath.Join(project, ".cursor", "rules", name), body)
	}
	want(t, scanHarness(t, "cursor", Options{Project: project}), CatRules, always, "listed only")
}

func TestAntigravityDocumentedFiles(t *testing.T) {
	home, repo := t.TempDir(), t.TempDir()
	gitRepo(t, repo)
	on := "---\ntrigger: always_on\n---\nbody"
	write(t, filepath.Join(home, ".gemini", "GEMINI.md"), "1")
	write(t, filepath.Join(home, ".gemini", "AGENTS.md"), "22")
	write(t, filepath.Join(home, ".gemini", "config", "GEMINI.md"), "333")
	write(t, filepath.Join(home, ".gemini", "config", "AGENTS.md"), "4444")
	write(t, filepath.Join(home, ".gemini", "config", "rules", "g.md"), on)
	write(t, filepath.Join(repo, "AGENTS.md"), "root agents")
	write(t, filepath.Join(repo, "GEMINI.md"), "root gemini")
	write(t, filepath.Join(repo, ".agents", "rules", "on.md"), on)
	write(t, filepath.Join(repo, ".agents", "rules", "nested", "no.md"), on)
	write(t, filepath.Join(repo, ".agents", "rules", "decide.md"), "---\ntrigger: model_decision\ndescription: when asked\n---\nbody")
	write(t, filepath.Join(repo, ".agents", "rules", "glob.md"), "---\ntrigger: glob\nglobs: \"*.go\"\ndescription: go\n---\nbody")
	write(t, filepath.Join(repo, ".agents", "rules", "bare.md"), "discarded: no frontmatter")
	write(t, filepath.Join(repo, "sub", ".agent", "rules", "old.md"), on)
	r := scanHarness(t, "antigravity", Options{Home: home, Project: filepath.Join(repo, "sub")})
	want(t, r, CatInstructions, "1", "22", "333", "4444", "root agents", "root gemini")
	want(t, r, CatRules, on, on, on, "when asked")
}
