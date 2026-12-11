// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// InstalledListingBytes is what a harness lists up front for the skills,
// subagent definitions and slash commands Downshift installed for harness
// under home, as they stand on disk: the frontmatter name and description of
// each (a plugin item also carries the plugin's "name:" prefix). Only
// Downshift's own count: a skill or agent file setup wrote (it carries the
// ownership marker) and, when the target's plugin is active, every skill,
// agent and command in the plugin's user install. The bodies, which load only
// on use, are not counted. The caller decides whether the harness lists them
// at all (core.HookContextCaps.ListsSkillDescriptions). Zero when nothing is
// there or nothing can be read.
func InstalledListingBytes(home, harness string) int {
	for _, t := range Targets {
		if t.Name != harness {
			continue
		}
		n := 0
		if t.SkillsDir != "" {
			root := filepath.Join(home, filepath.FromSlash(t.SkillsDir))
			for _, name := range installedSkills {
				n += ownedListing(filepath.Join(root, name, "SKILL.md"), name)
			}
		}
		if t.Agents != nil {
			for _, g := range t.Agents.List {
				n += ownedListing(filepath.Join(home, filepath.FromSlash(t.Agents.dest(g))), g.Name)
			}
		}
		if isPluginActive(Options{Home: home}, t) {
			n += pluginListing(Options{Home: home}, t)
		}
		return n
	}
	return 0
}

// ownedListing is the listing of the file at path when setup wrote it.
func ownedListing(path, stem string) int {
	b := readBounded(path)
	if b == nil || !configfile.Owns(b) {
		return 0
	}
	return frontmatterListing(b, stem)
}

// pluginListing is the listing of the skills, agents and commands in the first
// user install of t's plugin (the one the harness loads).
func pluginListing(o Options, t Target) int {
	dirs, err := pluginInstallDirs(o, t)
	if err != nil {
		return 0
	}
	prefix, _, _ := strings.Cut(t.Plugin, "@")
	prefix += ":"
	dir := dirs[0]
	n := 0
	if entries, err := os.ReadDir(filepath.Join(dir, "skills")); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				n += itemListing(filepath.Join(dir, "skills", e.Name(), "SKILL.md"), e.Name(), prefix)
			}
		}
	}
	for _, sub := range []string{"agents", "commands"} {
		entries, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if stem, ok := strings.CutSuffix(e.Name(), ".md"); ok && e.Type().IsRegular() {
				n += itemListing(filepath.Join(dir, sub, e.Name()), stem, prefix)
			}
		}
	}
	return n
}

// itemListing is one plugin item's listing, prefix included; zero when the
// file cannot be read.
func itemListing(path, stem, prefix string) int {
	b := readBounded(path)
	if b == nil {
		return 0
	}
	return len(prefix) + frontmatterListing(b, stem)
}

// readBounded reads a regular file of at most maxSteeringRead bytes; nil when
// it is missing, not a file, too large or unreadable.
func readBounded(path string) []byte {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxSteeringRead {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}
