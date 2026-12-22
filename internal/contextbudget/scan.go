// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// maxFileBytes caps one read; a larger file is measured by its size only.
const maxFileBytes = 1 << 20

// Options says whose files to read: Home is the user's home directory and
// Project the working directory a session would start in. Getenv reads the
// variable a harness declares for its home override (nil: no override).
// Budgets nil means DefaultBudgets.
type Options struct {
	Home, Project string
	Getenv        func(string) string
	Budgets       map[Category]int64
}

// Scan measures the fixed context files describes for harness and builds its
// report. Missing or unreadable files count as absent; Scan never writes.
func Scan(harness string, files core.ContextFiles, o Options) Report {
	s := &scanner{home: o.Home, seen: map[string]bool{}}
	if files.HomeEnv != "" && o.Getenv != nil {
		s.envDir, s.envHome = files.HomeEnvDir, o.Getenv(files.HomeEnv)
	}
	if abs, err := filepath.Abs(o.Project); err == nil && o.Project != "" {
		o.Project = abs
	}
	s.instructions(files, o.Project)
	listings := projectChain(o.Project, files.ListingsUp)
	for _, dir := range s.resolve(files.SkillDirs, listings) {
		s.skills(dir, "")
	}
	for _, dir := range s.resolve(files.AgentDirs, listings) {
		s.listed(CatAgents, dir, "")
	}
	for _, dir := range s.resolve(files.CommandDirs, listings) {
		s.listed(CatCommands, dir, "")
	}
	for _, dir := range s.resolve(files.RuleDirs, projectChain(o.Project, files.RulesUp)) {
		s.rules(dir, files)
	}
	s.plugins(files)
	return Build(harness, s.items, o.Budgets, undeclared(files)...)
}

// undeclared lists the categories files has no place for: where that harness
// keeps them is not known.
func undeclared(files core.ContextFiles) []Category {
	declared := map[Category]bool{
		CatInstructions: len(files.HomeInstructions)+len(files.ProjectInstructions) > 0,
		CatRules:        len(files.RuleDirs) > 0,
		CatSkills:       len(files.SkillDirs) > 0,
		CatAgents:       len(files.AgentDirs) > 0,
		CatCommands:     len(files.CommandDirs) > 0,
	}
	if files.PluginRegistry != "" { // a plugin can bring any listing
		declared[CatSkills], declared[CatAgents], declared[CatCommands] = true, true, true
	}
	return slices.DeleteFunc(slices.Clone(Categories), func(c Category) bool { return declared[c] })
}

// scanner accumulates items; seen holds the files already counted, so a file
// reached twice (an import cycle, a home that is also a parent of the project)
// counts once. envHome, when set, replaces the directory envDir below home.
type scanner struct {
	home, envDir, envHome string
	seen                  map[string]bool
	items                 []Item
}

// resolve turns ContextFiles entries into paths: "~/" below home, any other
// below each directory of chain. An entry with no known base is dropped.
func (s *scanner) resolve(entries, chain []string) []string {
	var out []string
	for _, e := range entries {
		rel, home := core.HomeRelative(e)
		if home {
			if p := s.homePath(rel); p != "" {
				out = append(out, p)
			}
			continue
		}
		for _, dir := range chain {
			out = append(out, filepath.Join(dir, filepath.FromSlash(rel)))
		}
	}
	return out
}

// homePath places a path below home, or below the harness's home override.
// Empty when home is unknown.
func (s *scanner) homePath(rel string) string {
	if rest, ok := strings.CutPrefix(rel, s.envDir+"/"); ok && s.envHome != "" {
		return filepath.Join(s.envHome, filepath.FromSlash(rest))
	}
	if s.home == "" {
		return ""
	}
	return filepath.Join(s.home, filepath.FromSlash(rel))
}

// read returns the content of the regular file at path (nil when it is larger
// than maxFileBytes), its size and whether it exists as a regular file.
func read(path string) ([]byte, int64, bool) {
	if path == "" {
		return nil, 0, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, 0, false
	}
	if info.Size() > maxFileBytes {
		return nil, info.Size(), true
	}
	b, err := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	if err != nil {
		return nil, 0, false
	}
	if len(b) > maxFileBytes {
		return nil, int64(len(b)), true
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

// projectChain is the project directory and the parents up says to read,
// nearest first.
func projectChain(project string, up core.LookUp) []string {
	if project == "" {
		return nil
	}
	chain := []string{filepath.Clean(project)}
	if up == core.LookUpNone {
		return chain
	}
	for dir := chain[0]; ; {
		if up == core.LookUpRepo {
			if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
				return chain
			}
		}
		dir = filepath.Dir(dir)
		if filepath.Dir(dir) == dir { // the filesystem root is never read
			break
		}
		chain = append(chain, dir)
	}
	if up == core.LookUpRepo { // no repository found
		return chain[:1]
	}
	return chain
}
