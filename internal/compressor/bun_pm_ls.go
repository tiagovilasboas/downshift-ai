// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatBunPmLs is the tree `bun pm ls` prints: a "<dir> node_modules (N)"
// header, then one "├── name@version" row per package. With --all each row
// may carry its own nested tree, and bun prints some scopes as a
// "├── @scope/" row followed by "  name@version" member rows. It is
// command-directed: the wrapper names it from the command line.
const FormatBunPmLs Format = "bun_pm_ls"

// BunPmLsReason names a bun package tree rewritten with no package lost: the
// tree drawing became indentation and runs of one scope share a line.
const BunPmLsReason = "bun pm ls tree indented"

var (
	reBunHeader = lazyre.New(`^(?:(?:\S.* )?node_modules(?: \(\d+\))?|\d+ deps)$`)
	reBunCount  = lazyre.New(`^ \((\d+)\)$`)
	reBunRow    = lazyre.New(`^((?:│   |    )*)(?:├── |└── )(\S+)$`)
	reBunMember = lazyre.New(`^  (\S+)$`)
	reBunSpec   = lazyre.New(`^(@[^/\s{},@]+/)?([^@\s{},/][^@\s{},]*@[^\s{},]+)$`)
	reBunScope  = lazyre.New(`^@[^/\s{},@]+/$`)
)

// stripBunPmLsCwd drops the project directory from the header when it is the
// cwd ("/work/app node_modules (6)" becomes "6 deps", "/work/app node_modules"
// becomes "node_modules"): the agent runs there, so the directory names
// nothing new. Any other directory, and a header
// with a danger word in it, keep their bytes. Packages are never touched.
func stripBunPmLsCwd(text, cwd string) string {
	prefixes := cwdPrefixes(cwd)
	if len(prefixes) == 0 {
		return text
	}
	head, rest, _ := strings.Cut(text, "\n")
	if keepLineRaw(head) {
		return text
	}
	for _, p := range prefixes {
		dir := strings.TrimRight(p, `/\`)
		if after, ok := strings.CutPrefix(head, dir+" node_modules"); ok && reBunHeader.MatchString("node_modules"+after) {
			head = "node_modules" + after
			if m := reBunCount.FindStringSubmatch(after); m != nil {
				head = m[1] + " deps"
			}
			break
		}
	}
	if rest == "" && !strings.HasSuffix(text, "\n") {
		return head
	}
	return head + "\n" + rest
}

// BunEntry is one package of a bun tree: its depth (0 for a top row) and its
// full name@version.
type BunEntry struct {
	Depth int
	Spec  string
}

// compressBunPmLs keeps the header as printed and writes each package as its
// full name@version, indented two spaces per level. A run of two or more
// packages of one scope at one level, none with children, shares a line as
// "@scope/{a@1,b@2}". Any line that is not a header, a row or a scope member
// keeps the output raw.
func compressBunPmLs(input []byte) ([]byte, bool, string) {
	lines := commandLines(input)
	if !reBunHeader.MatchString(lines[0]) {
		return input, false, "bun_pm_ls_unrecognized_preserved"
	}
	entries, ok := parseBunRows(lines[1:])
	if !ok {
		return input, false, "bun_pm_ls_unrecognized_preserved"
	}
	var out strings.Builder
	out.WriteString(lines[0] + "\n")
	writeBunEntries(&out, entries)
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, BunPmLsReason
}

// parseBunRows reads the rows under the header into packages, a scope group's
// members included. A group may only open at the top level and must hold a
// member.
func parseBunRows(lines []string) ([]BunEntry, bool) {
	var entries []BunEntry
	scope, open := "", false
	for _, line := range lines {
		if m := reBunMember.FindStringSubmatch(line); m != nil && scope != "" {
			if !reBunSpec.MatchString(m[1]) || strings.HasPrefix(m[1], "@") {
				return nil, false
			}
			entries = append(entries, BunEntry{0, scope + m[1]})
			open = false
			continue
		}
		if open {
			return nil, false
		}
		m := reBunRow.FindStringSubmatch(line)
		if m == nil {
			return nil, false
		}
		depth := utf8.RuneCountInString(m[1]) / 4
		scope = ""
		switch {
		case reBunScope.MatchString(m[2]) && depth == 0:
			scope, open = m[2], true
		case reBunSpec.MatchString(m[2]):
			entries = append(entries, BunEntry{depth, m[2]})
		default:
			return nil, false
		}
	}
	return entries, !open && len(entries) > 0
}

// writeBunEntries writes each package indented by its depth, joining a run of
// childless packages of one scope at one level.
func writeBunEntries(out *strings.Builder, entries []BunEntry) {
	leaf := func(i int) bool { return i+1 == len(entries) || entries[i+1].Depth <= entries[i].Depth }
	for i := 0; i < len(entries); {
		e := entries[i]
		indent := strings.Repeat("  ", e.Depth)
		scope := bunScope(e.Spec)
		j := i
		for scope != "" && j < len(entries) && entries[j].Depth == e.Depth && bunScope(entries[j].Spec) == scope && leaf(j) {
			j++
		}
		if j-i < 2 {
			out.WriteString(indent + e.Spec + "\n")
			i++
			continue
		}
		names := make([]string, 0, j-i)
		for _, m := range entries[i:j] {
			names = append(names, strings.TrimPrefix(m.Spec, scope))
		}
		out.WriteString(indent + scope + "{" + strings.Join(names, ",") + "}\n")
		i = j
	}
}

// bunScope is the "@scope/" of a scoped package, or "".
func bunScope(spec string) string {
	if m := reBunSpec.FindStringSubmatch(spec); m != nil {
		return m[1]
	}
	return ""
}

// BunPmLsEntries reads the packages of a bun tree, as printed by bun or as
// rewritten by compressBunPmLs: the lossless check compares the two lists.
func BunPmLsEntries(text []byte) ([]BunEntry, bool) {
	lines := commandLines(text)
	if len(lines) < 2 || !reBunHeader.MatchString(lines[0]) {
		return nil, false
	}
	if entries, ok := parseBunRows(lines[1:]); ok {
		return entries, true
	}
	var entries []BunEntry
	for _, line := range lines[1:] {
		body := strings.TrimLeft(line, " ")
		depth := (len(line) - len(body)) / 2
		scope, names, grouped := strings.Cut(body, "{")
		if !grouped {
			entries = append(entries, BunEntry{depth, body})
			continue
		}
		for _, n := range strings.Split(strings.TrimSuffix(names, "}"), ",") {
			entries = append(entries, BunEntry{depth, scope + n})
		}
	}
	return entries, true
}
