// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// maxFileBytes caps one read; a larger file is measured by its size only.
const maxFileBytes = 1 << 20

// Options says whose files to read: Home is the user's home directory and
// Project the working directory a session would start in. Budgets nil means
// DefaultBudgets.
type Options struct {
	Home, Project string
	Budgets       map[Category]int64
}

// Scan measures the fixed context files describes for harness and builds its
// report. Missing or unreadable files count as absent; Scan never writes.
func Scan(harness string, files core.ContextFiles, o Options) Report {
	s := &scanner{home: o.Home, seen: map[string]bool{}}
	s.instructions(files, o.Project)
	for _, e := range files.SkillDirs {
		s.skills(s.resolve(e, o.Project), "")
	}
	for _, e := range files.AgentDirs {
		s.flat(CatAgents, s.resolve(e, o.Project), "")
	}
	for _, e := range files.CommandDirs {
		s.flat(CatCommands, s.resolve(e, o.Project), "")
	}
	for _, e := range files.RuleDirs {
		s.rules(s.resolve(e, o.Project), files.RuleExts)
	}
	s.plugins(files)
	return Build(harness, s.items, o.Budgets)
}

// scanner accumulates items; seen holds the files already counted, so a file
// reached twice (an import cycle, a parent that is also the project) counts once.
type scanner struct {
	home  string
	seen  map[string]bool
	items []Item
}

// resolve turns a ContextFiles entry into a path: "~/" below home, else below
// project. Empty when its base is unknown.
func (s *scanner) resolve(entry, project string) string {
	rel, home := core.HomeRelative(entry)
	base := project
	if home {
		base = s.home
	}
	if base == "" {
		return ""
	}
	return filepath.Join(base, filepath.FromSlash(rel))
}

// read returns the content of the regular file at path (nil when it is larger
// than maxFileBytes), its size and whether it exists as a regular file.
func read(path string) ([]byte, int64, bool) {
	if path == "" {
		return nil, 0, false
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, 0, false
	}
	if info.Size() > maxFileBytes {
		return nil, info.Size(), true
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, false
	}
	return b, int64(len(b)), true
}

// claim marks path as counted and reports whether it was new.
func (s *scanner) claim(path string) bool {
	key := filepath.Clean(path)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		key = real
	}
	if s.seen[key] {
		return false
	}
	s.seen[key] = true
	return true
}

// add records an item named for display.
func (s *scanner) add(c Category, name, path string, n int64) {
	if name == "" {
		name = s.display(path)
	}
	s.items = append(s.items, Item{Category: c, Name: name, Path: path, Bytes: n})
}

// display shows path with home as "~", `/`-separated below it.
func (s *scanner) display(path string) string {
	if s.home != "" {
		if rel, err := filepath.Rel(s.home, path); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "~/" + filepath.ToSlash(rel)
		}
	}
	return path
}

// projectChain is the project directory and each parent up to the repository
// root (the first holding .git), nearest first; only the project directory
// when no parent holds .git.
func projectChain(project string) []string {
	if project == "" {
		return nil
	}
	var chain []string
	for dir := filepath.Clean(project); ; dir = filepath.Dir(dir) {
		chain = append(chain, dir)
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return chain
		}
		if filepath.Dir(dir) == dir {
			return chain[:1]
		}
	}
}
