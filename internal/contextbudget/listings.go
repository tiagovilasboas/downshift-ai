// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// maxRuleDepth bounds the walk below a rule directory.
const maxRuleDepth = 4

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

// flat lists the *.md files directly in dir (agents, commands).
func (s *scanner) flat(c Category, dir, prefix string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if stem, ok := strings.CutSuffix(e.Name(), ".md"); ok {
			s.listing(c, filepath.Join(dir, e.Name()), stem, prefix)
		}
	}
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

// rules counts every always-loaded rule file below dir whole; conditional
// ones load on a match or on request and are skipped.
func (s *scanner) rules(dir string, exts []string) {
	if dir == "" {
		return
	}
	root := dir
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		root = real
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if rel, rerr := filepath.Rel(root, p); rerr == nil && strings.Count(rel, string(filepath.Separator)) >= maxRuleDepth {
				return filepath.SkipDir
			}
			return nil
		}
		if !slices.Contains(exts, filepath.Ext(p)) {
			return nil
		}
		b, n, ok := read(p)
		if !ok || (b != nil && conditional(b)) || !s.claim(p) {
			return nil
		}
		s.add(CatRules, "", p, n)
		return nil
	})
}
