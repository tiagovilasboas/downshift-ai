// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatUnifiedDiff is the unified output of `diff -u` (or `diff -ru`): file
// sections open with "--- old" and "+++ new" lines, without git's
// "diff --git" header.
const FormatUnifiedDiff Format = "unified_diff"

// reUnifiedDiffDetect is the opening of a plain unified diff: the notes a
// recursive diff prints first, an optional `diff -ru a b` command line, then
// "--- ", "+++ " and a hunk header.
var reUnifiedDiffDetect = lazyre.New(`\A(?:(?:Only in |Common subdirectories: |Binary files )[^\n]*\n)*(?:diff -[^\n]*\n)?--- [^\n]+\n\+\+\+ [^\n]+\n@@ -\d+(?:,\d+)? \+\d+(?:,\d+)? @@`)

func isUnifiedDiff(input []byte) bool {
	return reUnifiedDiffDetect.Match(input)
}

// unifiedDiffMeta is a line diff prints between file sections: the per-file
// command line of a recursive diff and its notes on files only one side has.
func unifiedDiffMeta(line string) bool {
	for _, p := range []string{"diff -", "Only in ", "Binary files ", "Common subdirectories: "} {
		if strings.HasPrefix(line, p) {
			return true
		}
	}
	return false
}

// unifiedFile is one file section of a plain unified diff.
type unifiedFile struct {
	stat  ghDiffFileStat
	lines []string // the section as printed, hunk bodies trimmed
}

// parseUnifiedDiff walks a plain unified diff by its hunk counts. Any line the
// grammar does not account for makes it return ok=false, so the caller keeps
// the bytes raw. Hunk bodies are trimmed to ctx context lines around changes.
func parseUnifiedDiff(lines []string, ctx int) (meta []string, files []unifiedFile, ok bool) {
	var cur *unifiedFile
	var body []string
	oldLeft, newLeft := 0, 0
	flush := func() {
		if cur != nil && len(body) > 0 {
			cur.lines = append(cur.lines, trimContext(body, ctx)...)
		}
		body = body[:0]
	}
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		m := reGitDiffHunkCounts.FindStringSubmatch(line)
		switch {
		case oldLeft > 0 && newLeft > 0 && strings.HasPrefix(line, " "):
			oldLeft, newLeft = oldLeft-1, newLeft-1
			body = append(body, line)
		case oldLeft > 0 && strings.HasPrefix(line, "-"):
			oldLeft--
			cur.stat.dels++
			body = append(body, line)
		case newLeft > 0 && strings.HasPrefix(line, "+"):
			newLeft--
			cur.stat.adds++
			body = append(body, line)
		case strings.HasPrefix(line, `\ `) && cur != nil:
			body = append(body, line)
		case m != nil && cur != nil:
			flush()
			oldLeft, newLeft = hunkCount(m[1]), hunkCount(m[2])
			cur.lines = append(cur.lines, line)
			cur.stat.hunks = append(cur.stat.hunks, line)
		case strings.HasPrefix(line, "--- ") && i+1 < len(lines) && strings.HasPrefix(lines[i+1], "+++ "):
			flush()
			path, _, _ := strings.Cut(strings.TrimPrefix(lines[i+1], "+++ "), "\t")
			files = append(files, unifiedFile{stat: ghDiffFileStat{path: path}, lines: []string{line, lines[i+1]}})
			cur = &files[len(files)-1]
			i++
		case unifiedDiffMeta(line) && oldLeft == 0 && newLeft == 0:
			flush()
			if cur != nil {
				cur.lines = append(cur.lines, line)
			} else {
				meta = append(meta, line)
			}
		default:
			return nil, nil, false
		}
	}
	flush()
	return meta, files, len(files) > 0 && oldLeft == 0 && newLeft == 0
}

// compressUnifiedDiff trims a plain unified diff the way git diff is trimmed:
// unchanged context shrinks to contextLines around each change and every
// change line, file header, hunk header and note stays. A large diff becomes
// a per-file summary (path, +adds -dels, hunk headers), as git diff does. A
// line that looks like a secret anywhere keeps the whole output raw.
func compressUnifiedDiff(input []byte) ([]byte, bool, string) {
	lines := strings.Split(strings.TrimSuffix(string(input), "\n"), "\n")
	if diffAnySecret(lines) {
		return input, false, "unified_diff_secret_preserved"
	}
	ctx := contextLines
	if len(input) > largeDiffBytes {
		ctx = largeContextLines
	}
	meta, files, ok := parseUnifiedDiff(lines, ctx)
	if !ok {
		return input, false, "unified_diff_unrecognized_structure_preserved"
	}
	var b strings.Builder
	for _, l := range meta {
		b.WriteString(l + "\n")
	}
	if len(input) > largeDiffBytes && len(lines) > gitDiffSummaryMinLines {
		stats := make([]ghDiffFileStat, 0, len(files))
		for _, f := range files {
			stats = append(stats, f.stat)
		}
		b.WriteString(renderGhDiffStats(stats))
	} else {
		for _, f := range files {
			for _, l := range f.lines {
				b.WriteString(l + "\n")
			}
		}
		if !changeLinesPreserved(input, []byte(b.String())) {
			return input, false, "unified_diff_change_line_dropped_preserved"
		}
	}
	out := b.String()
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, fmt.Sprintf("compressed unified diff (%d files)", len(files))
}
