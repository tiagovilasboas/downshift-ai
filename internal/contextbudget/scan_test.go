// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func category(r Report, c Category) CategoryReport {
	for _, cr := range r.Categories {
		if cr.Category == c {
			return cr
		}
	}
	return CategoryReport{}
}

func TestLazyRegexpsCompile(t *testing.T) {
	if lazyre.CompileAll() == 0 {
		t.Fatal("no lazy expressions registered")
	}
}

func TestSkillListingCountsOnlyNameAndDescription(t *testing.T) {
	home := t.TempDir()
	body := strings.Repeat("body text that loads only on use\n", 200)
	write(t, filepath.Join(home, "sk", "alpha", "SKILL.md"), "---\nname: alpha\ndescription: \"Does alpha things\"\n---\n"+body)
	write(t, filepath.Join(home, "sk", "folded", "SKILL.md"), "---\ndescription: >\n  first line\n  second line\n---\n"+body)
	write(t, filepath.Join(home, "sk", "hidden", "SKILL.md"), "---\nname: hidden\ndescription: x\ndisable-model-invocation: true\n---\n")
	write(t, filepath.Join(home, "sk", "nodesc", "SKILL.md"), "---\nname: nodesc\n---\n"+body)
	r := Scan("h", core.ContextFiles{SkillDirs: []string{"~/sk"}}, Options{Home: home})
	got := category(r, CatSkills)
	want := int64(len("alpha") + len("Does alpha things") + len("folded") + len("first line second line"))
	if got.Count != 2 || got.Bytes != want {
		t.Fatalf("skills = %d items, %d bytes; want 2, %d", got.Count, got.Bytes, want)
	}
	if got.Largest[0].Name != "folded" {
		t.Fatalf("largest = %q, want folded", got.Largest[0].Name)
	}
}

func TestInstructionImportsFollowedOnceWithoutCycles(t *testing.T) {
	home := t.TempDir()
	write(t, filepath.Join(home, "cfg", "MAIN.md"), "intro\n@a.md and @missing.md\n`@code.md` is not an import\n```\n@fenced.md\n```\nmail me at x@a.md\n")
	write(t, filepath.Join(home, "cfg", "a.md"), "see @MAIN.md and @~/b.md.\n")
	write(t, filepath.Join(home, "b.md"), "back to @cfg/a.md\n")
	write(t, filepath.Join(home, "cfg", "code.md"), "never counted")
	write(t, filepath.Join(home, "cfg", "fenced.md"), "never counted")
	files := core.ContextFiles{HomeInstructions: [][]string{{"cfg/MAIN.md"}}, FollowsImports: true}
	got := category(Scan("h", files, Options{Home: home}), CatInstructions)
	names := map[string]bool{}
	for _, it := range got.Largest {
		names[it.Name] = true
	}
	if got.Count != 3 || !names["~/cfg/MAIN.md"] || !names["~/cfg/a.md"] || !names["~/b.md"] {
		t.Fatalf("instructions = %d %v, want MAIN.md, a.md and b.md once each", got.Count, names)
	}
	files.FollowsImports = false
	if n := category(Scan("h", files, Options{Home: home}), CatInstructions).Count; n != 1 {
		t.Fatalf("without imports = %d items, want 1", n)
	}
}

func TestInstructionsFirstAlternativeAndProjectChain(t *testing.T) {
	home, repo := t.TempDir(), t.TempDir()
	write(t, filepath.Join(home, ".x", "OVERRIDE.md"), "override")
	write(t, filepath.Join(home, ".x", "BASE.md"), "base, shadowed")
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(repo, "AGENTS.md"), "root rules")
	write(t, filepath.Join(repo, "sub", "AGENTS.md"), "sub rules")
	files := core.ContextFiles{
		HomeInstructions:    [][]string{{".x/OVERRIDE.md", ".x/BASE.md"}},
		ProjectInstructions: [][]string{{"AGENTS.md"}},
		InstructionsUp:      core.LookUpRepo,
	}
	got := category(Scan("h", files, Options{Home: home, Project: filepath.Join(repo, "sub")}), CatInstructions)
	want := int64(len("override") + len("root rules") + len("sub rules"))
	if got.Count != 3 || got.Bytes != want {
		t.Fatalf("instructions = %d items, %d bytes; want 3, %d", got.Count, got.Bytes, want)
	}
}

func TestRulesSkipConditionalFiles(t *testing.T) {
	project := t.TempDir()
	write(t, filepath.Join(project, "rules", "always.md"), "always on")
	write(t, filepath.Join(project, "rules", "nested", "inc.md"), "---\ninclusion: always\n---\nkept")
	write(t, filepath.Join(project, "rules", "paths.md"), "---\npaths:\n- src/**\n---\nonly on match")
	write(t, filepath.Join(project, "rules", "kiro.md"), "---\ninclusion: fileMatch\n---\nonly on match")
	write(t, filepath.Join(project, "rules", "notes.txt"), "not a rule")
	files := core.ContextFiles{RuleDirs: []string{"rules"}, RuleExts: []string{".md"}}
	got := category(Scan("h", files, Options{Project: project}), CatRules)
	if got.Count != 2 {
		t.Fatalf("rules = %d, want 2 (always.md, inc.md)", got.Count)
	}
}

func TestEnabledPluginItemsAreListedWithPrefix(t *testing.T) {
	home := t.TempDir()
	install := filepath.Join(home, "cache", "tool", "1.0")
	write(t, filepath.Join(install, "skills", "go", "SKILL.md"), "---\nname: go\ndescription: run\n---\n")
	write(t, filepath.Join(install, "agents", "coder.md"), "---\ndescription: codes\n---\n")
	off := filepath.Join(home, "cache", "off", "1.0")
	write(t, filepath.Join(off, "skills", "no", "SKILL.md"), "---\ndescription: off\n---\n")
	reg := `{"plugins":{"tool@mkt":[{"scope":"user","installPath":` + quote(install) + `}],"off@mkt":[{"installPath":` + quote(off) + `}]}}`
	write(t, filepath.Join(home, "reg.json"), reg)
	write(t, filepath.Join(home, "settings.json"), `{"enabledPlugins":{"tool@mkt":true,"off@mkt":false}}`)
	r := Scan("h", core.ContextFiles{PluginRegistry: "reg.json", PluginSettings: "settings.json"}, Options{Home: home})
	sk, ag := category(r, CatSkills), category(r, CatAgents)
	if sk.Count != 1 || sk.Largest[0].Name != "tool:go" || sk.Bytes != int64(len("tool:go")+len("run")) {
		t.Fatalf("plugin skills = %+v", sk)
	}
	if ag.Count != 1 || ag.Largest[0].Name != "tool:coder" {
		t.Fatalf("plugin agents = %+v", ag)
	}
}

// Only the user-scope install is the one listed: a project-scope one is skipped,
// even when it comes first in the registry.
func TestPluginProjectScopeInstallsAreNotListed(t *testing.T) {
	home := t.TempDir()
	for _, dir := range []string{"only", "proj", "user"} {
		write(t, filepath.Join(home, dir, "agents", dir+".md"), "---\ndescription: d\n---\n")
	}
	at := func(scope, dir string) string {
		return `{"scope":` + quote(scope) + `,"installPath":` + quote(filepath.Join(home, dir)) + `}`
	}
	write(t, filepath.Join(home, "reg.json"), `{"plugins":{"a@m":[`+at("project", "only")+`],"b@m":[`+at("project", "proj")+`,`+at("user", "user")+`]}}`)
	write(t, filepath.Join(home, "settings.json"), `{"enabledPlugins":{"a@m":true,"b@m":true}}`)
	r := Scan("h", core.ContextFiles{PluginRegistry: "reg.json", PluginSettings: "settings.json"}, Options{Home: home})
	if ag := category(r, CatAgents); ag.Count != 1 || ag.Largest[0].Name != "b:user" {
		t.Fatalf("plugin agents = %+v, want only b:user", ag)
	}
}

func quote(s string) string {
	return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"`
}

func TestEveryDeclaredHarnessScansAnEmptyHome(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	for _, h := range core.ContextFilesHarnesses() {
		files, _ := core.ContextFilesFor(h)
		if r := Scan(h, files, Options{Home: home, Project: project}); r.Items != 0 || len(r.Categories) != len(Categories) {
			t.Fatalf("%s on an empty home = %+v", h, r)
		}
	}
	if len(core.ContextFilesHarnesses()) == 0 {
		t.Fatal("no harness declares ContextFiles")
	}
}

func TestReadHandlesOversizedFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "big.md")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxFileBytes + 10); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	_ = f.Close()
	b, size, ok := read(p)
	if !ok || b != nil || size != maxFileBytes+10 {
		t.Fatalf("read(big) = len(%d), size %d, ok %v; want nil, %d, true", len(b), size, ok, maxFileBytes+10)
	}
}
