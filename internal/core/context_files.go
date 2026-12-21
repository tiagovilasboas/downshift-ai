// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

import "strings"

// ContextFiles says where a harness keeps the fixed context it loads into every
// session before the first prompt: always-loaded instruction files, the listing
// (name and description) of skills, subagent definitions and slash commands,
// and always-on rule files. Paths are `/`-separated; an entry that starts with
// "~/" is below home, any other is below the project directory. It is data for
// the read-out in internal/contextbudget, which names no harness. Declared from
// the harness's documentation and the paths `downshift setup` writes
// (internal/setup/targets.go); an empty field means not known, never "none".
type ContextFiles struct {
	// HomeInstructions are instruction files below home. Each entry lists
	// alternatives: the first one that exists is the one loaded.
	HomeInstructions [][]string
	// ProjectInstructions are instruction files looked up in the project
	// directory and each parent up to the repository root (the first directory
	// holding .git), with the same first-existing rule per entry.
	ProjectInstructions [][]string
	// FollowsImports means an "@path" token in an instruction file loads that
	// file too, relative to the importing file ("~/" is home).
	FollowsImports bool
	// SkillDirs hold one directory per skill with a SKILL.md; only its
	// frontmatter name and description are listed up front.
	SkillDirs []string
	// AgentDirs and CommandDirs hold *.md files whose frontmatter name and
	// description are listed up front.
	AgentDirs, CommandDirs []string
	// RuleDirs hold rule files (RuleExts) loaded whole, unless their
	// frontmatter makes them conditional (paths, globs, inclusion other than
	// always, alwaysApply false).
	RuleDirs []string
	RuleExts []string
	// PluginRegistry (below home) lists installed plugins with their install
	// paths; PluginSettings (below home) holds the enabledPlugins map. Each
	// enabled plugin's skills, agents and commands are listed like the user's.
	PluginRegistry, PluginSettings string
}

// contextFiles: Claude Code loads ~/.claude/CLAUDE.md, CLAUDE.md and
// .claude/CLAUDE.md from the working directory up, CLAUDE.local.md, imports
// "@path" (max 5 hops) and .claude/rules/*.md without a paths field
// (code.claude.com/docs/en/memory); skill, subagent and command descriptions
// are listed every session (capabilities_context.go). Codex reads
// AGENTS.override.md before AGENTS.md in ~/.codex and from the repository root
// down (setup/targets.go note; codex AGENTS.md guide). Antigravity loads both
// ~/.gemini/AGENTS.md and ~/.gemini/config/GEMINI.md; OpenCode, Kiro and
// KiroCrew: the steering and skill paths setup writes; Cursor: project
// AGENTS.md and .cursor/rules. Paths not listed here are not known.
var contextFiles = map[string]ContextFiles{
	"claude-code": {
		HomeInstructions:    [][]string{{".claude/CLAUDE.md"}},
		ProjectInstructions: [][]string{{"CLAUDE.md"}, {".claude/CLAUDE.md"}, {"CLAUDE.local.md"}},
		FollowsImports:      true,
		SkillDirs:           []string{"~/.claude/skills", ".claude/skills"},
		AgentDirs:           []string{"~/.claude/agents", ".claude/agents"},
		CommandDirs:         []string{"~/.claude/commands", ".claude/commands"},
		RuleDirs:            []string{"~/.claude/rules", ".claude/rules"},
		RuleExts:            []string{".md"},
		PluginRegistry:      ".claude/plugins/installed_plugins.json",
		PluginSettings:      ".claude/settings.json",
	},
	"cursor": {
		ProjectInstructions: [][]string{{"AGENTS.md"}},
		SkillDirs:           []string{"~/.cursor/skills"},
		RuleDirs:            []string{".cursor/rules"},
		RuleExts:            []string{".md", ".mdc"},
	},
	"codex": {
		HomeInstructions:    [][]string{{".codex/AGENTS.override.md", ".codex/AGENTS.md"}},
		ProjectInstructions: [][]string{{"AGENTS.override.md", "AGENTS.md"}},
		SkillDirs:           []string{"~/.codex/skills"},
	},
	"kiro": {
		SkillDirs: []string{"~/.kiro/skills"},
		RuleDirs:  []string{"~/.kiro/steering", ".kiro/steering"},
		RuleExts:  []string{".md"},
	},
	"kirocrew": {
		SkillDirs: []string{"~/.kiro/skills"},
		RuleDirs:  []string{"~/.kiro/crew/workspace/.kiro/steering"},
		RuleExts:  []string{".md"},
	},
	"antigravity": {
		HomeInstructions: [][]string{{".gemini/AGENTS.md"}, {".gemini/config/GEMINI.md"}},
		SkillDirs:        []string{"~/.gemini/config/skills"},
		AgentDirs:        []string{"~/.gemini/config/agents"},
	},
	"opencode": {
		HomeInstructions:    [][]string{{".config/opencode/AGENTS.md"}},
		ProjectInstructions: [][]string{{"AGENTS.md"}},
		SkillDirs:           []string{"~/.config/opencode/skills"},
	},
}

// ContextFilesFor returns where harness keeps its per-session fixed context.
func ContextFilesFor(harness string) (ContextFiles, bool) {
	f, ok := contextFiles[harness]
	return f, ok
}

// ContextFilesHarnesses lists the harnesses with ContextFiles, in the stable
// order of AllHarnessCaps.
func ContextFilesHarnesses() []string {
	var out []string
	for _, n := range AllHarnessCaps() {
		if _, ok := contextFiles[n.Harness]; ok {
			out = append(out, n.Harness)
		}
	}
	return out
}

// HomeRelative splits a ContextFiles directory entry: the path below home and
// true for a "~/" entry, else the path below the project and false.
func HomeRelative(entry string) (string, bool) {
	if rest, ok := strings.CutPrefix(entry, "~/"); ok {
		return rest, true
	}
	return entry, false
}
