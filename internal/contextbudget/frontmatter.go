// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// frontmatter returns the top-level keys of the YAML frontmatter that opens
// doc, each value folded to one line (block and continued scalars joined by a
// space, surrounding quotes dropped). A list value ("- a" lines) folds the
// same way, so a present key is non-empty. nil when doc has no frontmatter.
func frontmatter(doc []byte) map[string]string {
	text := strings.ReplaceAll(string(doc), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return nil
	}
	front, _, ok := strings.Cut(rest, "\n---")
	if !ok {
		return nil
	}
	lines := map[string][]string{}
	key := ""
	for _, line := range strings.Split(front, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "" || strings.HasPrefix(trimmed, "#"):
			continue
		case line[0] == ' ' || line[0] == '\t' || strings.HasPrefix(line, "- "):
			if key != "" {
				if t := strings.TrimSpace(stripInlineComment(trimmed)); t != "" {
					lines[key] = append(lines[key], t)
				}
			}
		default:
			k, v, _ := strings.Cut(line, ":")
			key = strings.TrimSpace(k)
			lines[key] = nil
			if v = strings.TrimSpace(stripInlineComment(v)); v != "" && strings.Trim(v, ">|-+") != "" {
				lines[key] = []string{v}
			}
		}
	}
	out := make(map[string]string, len(lines))
	for k, v := range lines {
		out[k] = unquote(strings.Join(v, " "))
	}
	return out
}

// stripInlineComment removes an unquoted YAML inline comment ("# ...")
// preceded by whitespace.
func stripInlineComment(s string) string {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' && quote == '"' && i+1 < len(s) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == '#' && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
			return s[:i]
		}
	}
	return s
}

// yamlEmpty reports whether a frontmatter value is absent or an empty YAML
// literal ([], {}, null, ~).
func yamlEmpty(v string) bool {
	switch strings.TrimSpace(v) {
	case "", "[]", "{}", "null", "~":
		return true
	}
	return false
}

// unquote drops one pair of surrounding quotes.
func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}

// listingBytes is what a harness lists up front for a skill, agent or command
// file: its frontmatter name (stem when absent) plus description. Zero when it
// has no description or opts out of model invocation.
func listingBytes(doc []byte, stem string) (name string, n int64) {
	fm := frontmatter(doc)
	desc := fm["description"]
	if desc == "" || fm["disable-model-invocation"] == "true" {
		return "", 0
	}
	name = fm["name"]
	if name == "" {
		name = stem
	}
	return name, int64(len(name) + len(desc))
}

// conditional reports whether a rule file loads only on a match or on request:
// a paths, globs or fileMatchPattern key, or an inclusion other than always. A
// file with none of them is always loaded.
func conditional(fm map[string]string) bool {
	for _, k := range []string{"paths", "globs", "fileMatchPattern"} {
		if !yamlEmpty(fm[k]) {
			return true
		}
	}
	v, ok := fm["inclusion"]
	return ok && v != "always"
}

// ruleBytes is how much of a rule file of size n loads up front: all of it,
// its description only, or nothing. A nil doc (too large to read) has no
// frontmatter to go by.
func ruleBytes(doc []byte, n int64, load core.RuleActivation) int64 {
	fm := frontmatter(doc)
	if load.Key == "" {
		if conditional(fm) {
			return 0
		}
		return n
	}
	if fm[load.Key] == load.Always {
		return n
	}
	if (load.Listed == "" || fm[load.Key] == load.Listed) && (load.ListedUnless == "" || yamlEmpty(fm[load.ListedUnless])) {
		return int64(len(fm["description"]))
	}
	return 0
}
