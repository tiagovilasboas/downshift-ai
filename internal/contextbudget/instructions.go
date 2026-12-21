// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// maxImportDepth is how many "@path" hops are followed from a loaded file.
const maxImportDepth = 5

// importRe matches an "@path" token at the start of a line or after a space
// or an opening bracket; the path is relative, "./", "../" or "~/".
var importRe = lazyre.New(`(?:^|[\s(\[])@((?:~/|\.{1,2}/)?[A-Za-z0-9_][A-Za-z0-9_./\-]*)`)

// instructions counts the home instruction files, then the project ones from
// the repository root down to the project, following imports when the harness
// does.
func (s *scanner) instructions(files core.ContextFiles, project string) {
	for _, alts := range files.HomeInstructions {
		s.firstExisting(alts, s.home, files.FollowsImports)
	}
	chain := projectChain(project)
	for i := len(chain) - 1; i >= 0; i-- {
		for _, alts := range files.ProjectInstructions {
			s.firstExisting(alts, chain[i], files.FollowsImports)
		}
	}
}

// firstExisting counts the first of alts that exists below base.
func (s *scanner) firstExisting(alts []string, base string, follow bool) {
	if base == "" {
		return
	}
	for _, rel := range alts {
		path := filepath.Join(base, filepath.FromSlash(rel))
		if _, _, ok := read(path); ok {
			s.instruction(path, follow, 0)
			return
		}
	}
}

// instruction counts one instruction file once, then what it imports.
func (s *scanner) instruction(path string, follow bool, depth int) {
	b, n, ok := read(path)
	if !ok || !s.claim(path) {
		return
	}
	s.add(CatInstructions, "", path, n)
	if !follow || depth >= maxImportDepth || b == nil {
		return
	}
	for _, target := range importTargets(b) {
		s.instruction(s.importPath(path, target), follow, depth+1)
	}
}

// importPath resolves an import target against the importing file's directory,
// or home for "~/".
func (s *scanner) importPath(from, target string) string {
	if rest, ok := strings.CutPrefix(target, "~/"); ok {
		if s.home == "" {
			return ""
		}
		return filepath.Join(s.home, filepath.FromSlash(rest))
	}
	return filepath.Join(filepath.Dir(from), filepath.FromSlash(target))
}

// importTargets lists the "@path" tokens of doc outside fenced code blocks and
// inline code spans, trailing punctuation dropped.
func importTargets(doc []byte) []string {
	var out []string
	fenced := false
	for _, line := range strings.Split(string(doc), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		for _, m := range importRe.Get().FindAllStringSubmatch(stripCodeSpans(line), -1) {
			if t := strings.TrimRight(m[1], ".,;:"); t != "" {
				out = append(out, t)
			}
		}
	}
	return out
}

// stripCodeSpans blanks the text between backtick pairs.
func stripCodeSpans(line string) string {
	parts := strings.Split(line, "`")
	for i := 1; i < len(parts); i += 2 {
		parts[i] = ""
	}
	return strings.Join(parts, " ")
}
