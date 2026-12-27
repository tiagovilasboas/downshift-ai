// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// Resolve points t at the config directory the harness itself would use: the
// one named by its ConfigDirEnv variable when that is set, else t unchanged.
// Every path of a Target is relative to HOME, so the directory is kept as a
// path relative to HOME too (with ".." when it is outside), and the steps that
// join it need no special case. It fails only when no such path exists (another
// drive on Windows): wiring the default directory instead would be the silent
// mistake this avoids.
func (o Options) Resolve(t Target) (Target, error) {
	if t.ConfigDirEnv == "" || o.Getenv == nil {
		return t, nil
	}
	dir := o.Getenv(t.ConfigDirEnv)
	if dir == "" {
		return t, nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return t, fmt.Errorf("%s=%s: %w", t.ConfigDirEnv, dir, err)
	}
	rel, err := filepath.Rel(o.Home, abs)
	if err != nil {
		return t, fmt.Errorf("%s=%s cannot be reached from the home directory %s: %w", t.ConfigDirEnv, dir, o.Home, err)
	}
	return t.moveTo(filepath.ToSlash(rel), Display(o.Home, abs)), nil
}

// moveTo returns a copy of t with its files under dir (relative to HOME, with
// slashes); shown is dir as the notes print it. The table row is not changed.
func (t Target) moveTo(dir, shown string) Target {
	old := t.ConfigDir
	move := func(p string) string {
		if rest, ok := strings.CutPrefix(p, old+"/"); ok {
			return path.Join(dir, rest)
		}
		return p
	}
	t.ConfigDir, t.moved = dir, true
	t.File, t.SkillsDir = move(t.File), move(t.SkillsDir)
	if t.Steering != nil {
		s := *t.Steering
		s.Path = move(s.Path)
		t.Steering = &s
	}
	if t.Mcp != nil {
		// Claude Code keeps ~/.claude.json beside the default directory, and
		// .claude.json inside a directory named by the variable.
		m := *t.Mcp
		m.File = path.Join(dir, path.Base(m.File))
		t.Mcp = &m
	}
	// Display prints "~/..." with slashes, and a path outside HOME as the OS does.
	sep := string(filepath.Separator)
	if strings.HasPrefix(shown, "~/") {
		sep = "/"
	}
	defaults := make([]Default, len(t.Defaults))
	for i, d := range t.Defaults {
		d.Note = strings.ReplaceAll(d.Note, "~/"+old+"/", strings.TrimSuffix(shown, sep)+sep)
		defaults[i] = d
	}
	t.Defaults = defaults
	return t
}
