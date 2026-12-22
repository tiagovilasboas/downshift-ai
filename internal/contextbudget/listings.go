// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// maxWalkDepth bounds the walk below a rule, agent or command directory: files
// at most this many levels below it count.
const maxWalkDepth = 5

// skills lists dir/<name>/SKILL.md: name and description only, the body loads
// on use. prefix ("plugin:") is prepended to the listed name, as the harness
// lists a plugin's items.
func (s *scanner) skills(dir, prefix string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		path := filepath.Join(dir, e.Name(), "SKILL.md")
		s.listing(CatSkills, path, e.Name(), prefix)
	}
}

// listed lists the *.md files below dir (agents, commands). A subdirectory
// joins the listed name ("sub:name"), except for an agent outside a plugin,
// which is known by its own name alone.
func (s *scanner) listed(c Category, dir, prefix string) {
	walkFiles(dir, maxWalkDepth, func(sub, path string) {
		stem, ok := strings.CutSuffix(filepath.Base(path), ".md")
		if !ok {
			return
		}
		p := prefix
		if sub != "." && (c == CatCommands || prefix != "") {
			p += strings.ReplaceAll(filepath.ToSlash(sub), "/", ":") + ":"
		}
		s.listing(c, path, stem, p)
	})
}

// listing counts one listed item once, when it has a description.
func (s *scanner) listing(c Category, path, stem, prefix string) {
	b, _, ok := read(path)
	if !ok || b == nil {
		return
	}
	name, n := listingBytes(b, stem)
	if n == 0 || !s.claim(path) {
		return
	}
	s.add(c, prefix+name, path, int64(len(prefix))+n)
}

// rules counts what loads up front of each rule file below dir.
func (s *scanner) rules(dir string, files core.ContextFiles) {
	depth := maxWalkDepth
	if files.RulesFlat {
		depth = 1
	}
	walkFiles(dir, depth, func(_, path string) {
		if !slices.Contains(files.RuleExts, filepath.Ext(path)) {
			return
		}
		b, size, ok := read(path)
		if !ok {
			return
		}
		if n := ruleBytes(b, size, files.RuleLoad); n > 0 && s.claim(path) {
			s.add(CatRules, "", path, n)
		}
	})
}

// walkFiles calls visit for each file at most depth levels below dir, with its
// directory relative to dir ("." for dir itself). A missing dir has none.
func walkFiles(dir string, depth int, visit func(sub, path string)) {
	root := dir
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		root = real
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if rel, rerr := filepath.Rel(root, p); rerr == nil && rel != "." && strings.Count(rel, string(filepath.Separator))+1 >= depth {
				return filepath.SkipDir
			}
			return nil
		}
		if sub, rerr := filepath.Rel(root, filepath.Dir(p)); rerr == nil {
			visit(sub, p)
		}
		return nil
	})
}
