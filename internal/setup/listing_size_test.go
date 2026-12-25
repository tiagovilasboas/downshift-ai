// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/skills"
)

func TestFrontmatterListing(t *testing.T) {
	cases := []struct {
		name, doc, stem string
		want            int
	}{
		{"plain", "---\nname: ab\ndescription: cde\n---\nbody", "x", 5},
		{"double quoted", "---\nname: ab\ndescription: \"cde\"\n---\n", "x", 5},
		{"single quoted", "---\nname: 'ab'\ndescription: 'cde'\n---\n", "x", 5},
		{"folded block", "---\nname: ab\ndescription: >\n  one two\n  three\nmodel: x\n---\n", "x", 2 + len("one two three")},
		{"continued plain scalar", "---\nname: ab\ndescription: one\n  two\n---\n", "x", 2 + len("one two")},
		{"crlf", "---\r\nname: ab\r\ndescription: cde\r\n---\r\n", "x", 5},
		{"no name takes the stem", "---\ndescription: cde\nargument-hint: [x]\n---\n", "status", len("status") + 3},
		{"comment and list keys ignored", "---\n# Written by `downshift setup`\nname: ab\ndescription: cde\ncapabilities:\n  - long-item\n---\n", "x", 5},
		{"no frontmatter", "name: ab\ndescription: cde\n", "x", 0},
		{"unclosed frontmatter", "---\nname: ab\ndescription: cde\n", "x", 0},
		{"no description", "---\nname: ab\n---\n", "x", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := frontmatterListing([]byte(tc.doc), tc.stem); got != tc.want {
				t.Fatalf("frontmatterListing = %d, want %d", got, tc.want)
			}
		})
	}
}

// writeFile writes body at home/rel, creating the folders.
func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// installOwnedSkills writes every installed skill's SKILL.md under the
// claude-code skills folder as setup does, and returns their listing bytes.
func installOwnedSkills(t *testing.T, home string) int {
	t.Helper()
	n := 0
	for _, name := range installedSkills {
		body, err := skills.FS.ReadFile(name + "/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(home, ".claude", "skills", name, "SKILL.md"), ownedMarkdown(string(body)))
		n += frontmatterListing(body, name)
	}
	return n
}

// activatePlugin enables downshift@downshift and registers a user install at dir.
func activatePlugin(t *testing.T, home, dir string, enabled bool) {
	t.Helper()
	settings, _ := json.Marshal(map[string]any{"enabledPlugins": map[string]any{"downshift@downshift": enabled}})
	writeFile(t, filepath.Join(home, ".claude", "settings.json"), string(settings))
	reg, _ := json.Marshal(map[string]any{"plugins": map[string]any{
		"downshift@downshift": []map[string]string{{"scope": "user", "installPath": dir}},
	}})
	writeFile(t, filepath.Join(home, ".claude", filepath.FromSlash(PluginRegistryRel)), string(reg))
}

// fakePlugin lays out one skill, one agent and one command; its listing is
// 3 items x len("downshift:") plus each name and description.
func fakePlugin(t *testing.T) (string, int) {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "skills", "sk", "SKILL.md"), "---\nname: sk\ndescription: skill\n---\nbody")
	writeFile(t, filepath.Join(dir, "agents", "ag.md"), "---\nname: ag\ndescription: \"agent\"\nmodel: x\n---\nbody")
	writeFile(t, filepath.Join(dir, "commands", "cmd.md"), "---\ndescription: command\n---\nbody")
	writeFile(t, filepath.Join(dir, "agents", "notes.toml"), "x")
	return dir, 3*len("downshift:") + (2 + 5) + (2 + 5) + (3 + 7)
}

func TestInstalledListingBytes(t *testing.T) {
	cases := []struct {
		name    string
		harness string
		prepare func(t *testing.T, home string) int // returns the expected bytes
	}{
		{"nothing installed", "claude-code", func(*testing.T, string) int { return 0 }},
		{"unknown harness", "nope", func(t *testing.T, home string) int { installOwnedSkills(t, home); return 0 }},
		{"setup's own skills", "claude-code", installOwnedSkills},
		{"a user's skill in an installed name is not ours", "claude-code", func(t *testing.T, home string) int {
			writeFile(t, filepath.Join(home, ".claude", "skills", skills.Audit, "SKILL.md"), "---\nname: downshift-audit\ndescription: mine\n---\n")
			return 0
		}},
		{"a user's other skill is never counted", "claude-code", func(t *testing.T, home string) int {
			writeFile(t, filepath.Join(home, ".claude", "skills", "mine", "SKILL.md"), "---\nname: mine\ndescription: mine\n---\n<!-- Written by `downshift setup` -->")
			return 0
		}},
		{"active plugin", "claude-code", func(t *testing.T, home string) int {
			dir, n := fakePlugin(t)
			activatePlugin(t, home, dir, true)
			return n
		}},
		{"plugin installed but disabled", "claude-code", func(t *testing.T, home string) int {
			dir, _ := fakePlugin(t)
			activatePlugin(t, home, dir, false)
			return 0
		}},
		{"setup skills and active plugin both listed", "claude-code", func(t *testing.T, home string) int {
			dir, n := fakePlugin(t)
			activatePlugin(t, home, dir, true)
			return n + installOwnedSkills(t, home)
		}},
		{"setup's own agents", "antigravity", func(t *testing.T, home string) int {
			n := 0
			for _, tg := range Targets {
				if tg.Name != "antigravity" {
					continue
				}
				for _, g := range tg.Agents.List {
					writeFile(t, filepath.Join(home, filepath.FromSlash(tg.Agents.dest(g))), string(g.render()))
					n += len(g.Name) + len(g.Description)
				}
			}
			return n
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			want := tc.prepare(t, home)
			if got := InstalledListingBytes(home, tc.harness); got != want {
				t.Fatalf("InstalledListingBytes = %d, want %d", got, want)
			}
		})
	}
}

// The listing a default Claude Code install adds, measured from the
// repository's own files: setup's skills, and the plugin served from the
// repository root (every skill, agent and command it carries).
func TestInstalledListingBytesDefaultClaudeCode(t *testing.T) {
	home := t.TempDir()
	setupOnly := installOwnedSkills(t, home)
	if setupOnly <= 0 || InstalledListingBytes(home, "claude-code") != setupOnly {
		t.Fatalf("setup skills listing = %d", setupOnly)
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	pluginHome := t.TempDir()
	activatePlugin(t, pluginHome, root, true)
	plugin := InstalledListingBytes(pluginHome, "claude-code")
	if plugin <= setupOnly {
		t.Fatalf("plugin listing = %d, want above the setup skills' %d", plugin, setupOnly)
	}
	t.Logf("claude-code listing: setup skills %d bytes, plugin %d bytes", setupOnly, plugin)
}

// listingBudget caps what a fresh claude-code install (setup's skills plus the
// plugin) lists in every session. It is the measured size plus about 10%: a
// longer description or a new item must earn its bytes here.
const listingBudget = 4490

func TestInstalledListingBytesStaysUnderBudget(t *testing.T) {
	home := t.TempDir()
	installOwnedSkills(t, home)
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	activatePlugin(t, home, root, true)
	got := InstalledListingBytes(home, "claude-code")
	t.Logf("fresh claude-code listing: %d bytes (budget %d)", got, listingBudget)
	if got > listingBudget {
		t.Fatalf("listing = %d bytes, over the %d budget", got, listingBudget)
	}
}
