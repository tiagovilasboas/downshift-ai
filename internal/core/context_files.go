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
	// HomeEnv names the environment variable whose value, when set, replaces
	// the directory HomeEnvDir below home. Empty means none is known.
	HomeEnv, HomeEnvDir string
	// HomeInstructions are instruction files below home. Each entry lists
	// alternatives: the first one that exists is the one loaded.
	HomeInstructions [][]string
	// ProjectInstructions are instruction files looked up in the project
	// directory and in the parents InstructionsUp names, with the same
	// first-existing rule per entry.
	ProjectInstructions [][]string
	// InstructionsUp, ListingsUp (skills, agents, commands) and RulesUp say how
	// far above the project directory its entries are looked up too.
	InstructionsUp, ListingsUp, RulesUp LookUp
	// FollowsImports means an "@path" token in an instruction file loads that
	// file too, relative to the importing file ("~/" is home).
	FollowsImports bool
	// SkillDirs hold one directory per skill with a SKILL.md; only its
	// frontmatter name and description are listed up front.
	SkillDirs []string
	// AgentDirs and CommandDirs hold *.md files, in subdirectories too, whose
	// frontmatter name and description are listed up front.
	AgentDirs, CommandDirs []string
	// RuleDirs hold rule files (RuleExts), in subdirectories too unless
	// RulesFlat. RuleLoad says which of them load; its zero value loads each
	// one whole unless its frontmatter makes it conditional (paths, globs,
	// inclusion other than always).
	RuleDirs  []string
	RuleExts  []string
	RulesFlat bool
	RuleLoad  RuleActivation
	// PluginRegistry (below home) lists installed plugins with their install
	// paths; PluginSettings (below home) holds the enabledPlugins map. Each
	// enabled plugin's skills, agents and commands are listed like the user's.
	PluginRegistry, PluginSettings string
}

// LookUp says how far above the project directory a harness looks for files.
type LookUp int

const (
	// LookUpNone reads the project directory only.
	LookUpNone LookUp = iota
	// LookUpRepo adds each parent up to the repository root (the first
	// directory holding .git); outside a repository it is LookUpNone.
	LookUpRepo
	// LookUpAll adds every parent except the filesystem root.
	LookUpAll
)

// RuleActivation describes a harness whose rule files are off unless their
// frontmatter turns them on: Key set to Always loads the file whole, and one
// with a description lists only that description when Key is Listed (empty:
// any other value) and the ListedUnless key is absent. Any other file loads
// nothing up front.
type RuleActivation struct {
	Key, Always, Listed, ListedUnless string
}

// contextFiles: Claude Code loads ~/.claude/CLAUDE.md, then CLAUDE.md,
// .claude/CLAUDE.md, CLAUDE.local.md and .claude/rules/*.md without a paths
// field from the working directory and every directory above it, and imports
// "@path" (code.claude.com/docs/en/memory); skill, subagent and command
// descriptions are listed every session, found from the working directory up to
// the repository root (docs/en/skills, docs/en/sub-agents). Codex reads
// AGENTS.override.md before AGENTS.md in ~/.codex and from the repository root
// down (setup/targets.go note; codex AGENTS.md guide). Antigravity:
// antigravity.google/docs/rules.md (checked 2026-12-21). OpenCode, Kiro and
// KiroCrew: the steering and skill paths setup writes; Cursor: project
// AGENTS.md and the .mdc files of .cursor/rules (a plain .md is ignored there).
// Paths not listed here are not known.
var contextFiles = map[string]ContextFiles{
	"claude-code": {
		HomeEnv:             "CLAUDE_CONFIG_DIR",
		HomeEnvDir:          ".claude",
		HomeInstructions:    [][]string{{".claude/CLAUDE.md"}},
		ProjectInstructions: [][]string{{"CLAUDE.md"}, {".claude/CLAUDE.md"}, {"CLAUDE.local.md"}},
		InstructionsUp:      LookUpAll,
		ListingsUp:          LookUpRepo,
		RulesUp:             LookUpAll,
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
		InstructionsUp:      LookUpRepo,
		SkillDirs:           []string{"~/.cursor/skills"},
		RuleDirs:            []string{".cursor/rules"},
		RuleExts:            []string{".mdc"},
		RuleLoad:            RuleActivation{Key: "alwaysApply", Always: "true", ListedUnless: "globs"},
	},
	"codex": {
		HomeEnv:             "CODEX_HOME",
		HomeEnvDir:          ".codex",
		HomeInstructions:    [][]string{{".codex/AGENTS.override.md", ".codex/AGENTS.md"}},
		ProjectInstructions: [][]string{{"AGENTS.override.md", "AGENTS.md"}},
		InstructionsUp:      LookUpRepo,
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
		HomeInstructions:    [][]string{{".gemini/AGENTS.md"}, {".gemini/GEMINI.md"}, {".gemini/config/AGENTS.md"}, {".gemini/config/GEMINI.md"}},
		ProjectInstructions: [][]string{{"AGENTS.md"}, {"GEMINI.md"}, {".agents/AGENTS.md"}, {".agents/GEMINI.md"}},
		InstructionsUp:      LookUpRepo,
		SkillDirs:           []string{"~/.gemini/config/skills"},
		AgentDirs:           []string{"~/.gemini/config/agents"},
		RuleDirs:            []string{"~/.gemini/config/rules", ".agents/rules", ".agent/rules"},
		RulesUp:             LookUpRepo,
		RuleExts:            []string{".md"},
		RulesFlat:           true,
		RuleLoad:            RuleActivation{Key: "trigger", Always: "always_on", Listed: "model_decision"},
	},
	"opencode": {
		HomeInstructions:    [][]string{{".config/opencode/AGENTS.md"}},
		ProjectInstructions: [][]string{{"AGENTS.md"}},
		InstructionsUp:      LookUpRepo,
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
