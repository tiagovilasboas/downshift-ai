// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import "strings"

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
				lines[key] = append(lines[key], trimmed)
			}
		default:
			k, v, _ := strings.Cut(line, ":")
			key = strings.TrimSpace(k)
			lines[key] = nil
			if v = strings.TrimSpace(v); v != "" && strings.Trim(v, ">|-+") != "" {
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
// a paths, globs or fileMatchPattern key, an inclusion other than always, or
// alwaysApply false. A file with none of them is always loaded.
func conditional(doc []byte) bool {
	fm := frontmatter(doc)
	for _, k := range []string{"paths", "globs", "fileMatchPattern"} {
		if fm[k] != "" {
			return true
		}
	}
	if v, ok := fm["inclusion"]; ok && v != "always" {
		return true
	}
	return fm["alwaysApply"] == "false"
}
