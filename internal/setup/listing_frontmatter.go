// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import "strings"

// frontmatterListing is the byte length of the name and description in the
// YAML frontmatter of a skill, agent or command file: what a harness lists for
// it up front. A file with no name key is listed under stem (a command takes
// its file name). A multi-line description (a block or a continued plain
// scalar) counts its lines joined by one space, the way YAML folds them. Zero
// when the file has no frontmatter or no description.
func frontmatterListing(b []byte, stem string) int {
	doc := strings.ReplaceAll(string(b), "\r\n", "\n")
	rest, ok := strings.CutPrefix(doc, "---\n")
	if !ok {
		return 0
	}
	front, _, ok := strings.Cut(rest, "\n---")
	if !ok {
		return 0
	}
	vals := map[string][]string{}
	key := ""
	for _, line := range strings.Split(front, "\n") {
		switch {
		case strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#"):
			continue
		case line[0] == ' ' || line[0] == '\t':
			if key != "" {
				vals[key] = append(vals[key], strings.TrimSpace(line))
			}
		default:
			k, v, _ := strings.Cut(line, ":")
			key = strings.TrimSpace(k)
			if v = strings.TrimSpace(v); v != "" && strings.Trim(v, ">|-+") != "" {
				vals[key] = []string{v}
			}
		}
	}
	desc := scalarValue(vals["description"])
	if desc == "" {
		return 0
	}
	name := scalarValue(vals["name"])
	if name == "" {
		name = stem
	}
	return len(name) + len(desc)
}

// scalarValue joins a YAML scalar's lines and drops its surrounding quotes.
func scalarValue(lines []string) string {
	v := strings.Join(lines, " ")
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		v = v[1 : len(v)-1]
	}
	return v
}
