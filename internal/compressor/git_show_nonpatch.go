// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Non-patch git show transcripts: --stat blocks, renames, mode changes and
// binary-only commits carry no hunks, so they are summarised from their file
// rows instead of being trimmed like a unified diff.

var (
	reGitShowNonPatch = lazyre.New(`(?m)^(?:rename from |Binary files |new file mode |deleted file mode |old mode )`)
	reGitShowHead     = lazyre.New(`^(?:Merge|Author|Date|AuthorDate|Commit|CommitDate): `)
)

func compressGitShowNonPatch(input []byte) ([]byte, bool, string) {
	var head, stat, rows []string
	summary, hasMeta, inDiff, curPath := "", false, false, ""
	for _, l := range strings.Split(strings.TrimSuffix(string(input), "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "), reGitCombinedHeader.MatchString(l):
			inDiff, curPath = true, diffHeaderPath(l)
			if !strings.HasPrefix(l, "diff --git ") {
				_, curPath, _ = strings.Cut(strings.TrimPrefix(l, "diff --"), " ")
			}
			rows = append(rows, "mode: "+curPath)
		case inDiff && strings.HasPrefix(l, "rename from "):
			rows[len(rows)-1] = "rename: " + l[len("rename from "):] + " -> " + curPath
		case inDiff && strings.HasPrefix(l, "Binary files "):
			rows[len(rows)-1] = "binary: " + curPath
		case inDiff && (strings.HasPrefix(l, "new file mode ") || strings.HasPrefix(l, "deleted file mode ")) && strings.HasPrefix(rows[len(rows)-1], "mode: "):
			rows[len(rows)-1] = strings.SplitN(l, " ", 2)[0] + ": " + curPath
		case inDiff && (l == "" || reGitDiffIndex.MatchString(l) || reGitDiffFileMeta.MatchString(l)):
		case !inDiff && len(stat) == 0 && reGitShowCommit.MatchString(l):
			head = append(head, l)
		case !inDiff && len(stat) == 0 && reGitShowHead.MatchString(l):
			head, hasMeta = append(head, l), true
		case !inDiff && len(stat) == 0 && (l == "" || strings.HasPrefix(l, "    ")):
			if summary == "" && strings.TrimSpace(l) != "" {
				summary = l
			}
		case !inDiff && (reGitStatFile.MatchString(l) || reGitStatSummary.MatchString(l)):
			stat = append(stat, l)
		case !inDiff && len(stat) > 0 && (strings.HasPrefix(l, " create mode ") || strings.HasPrefix(l, " delete mode ") || strings.HasPrefix(l, " rename ") || strings.HasPrefix(l, " copy ")):
			rows = append(rows, l)
		default:
			if reDangerWord.MatchString(l) {
				return input, false, "git_diff_danger_word_preserved"
			}
			return input, false, "git_show_unrecognized_structure_preserved"
		}
	}
	if !hasMeta || (len(stat) > 0 && !isGitStatBlock(stat)) || (len(stat) == 0 && len(rows) == 0) {
		return input, false, "git_show_unrecognized_structure_preserved"
	}
	if reGitDiffSecretValue.Match(input) {
		return input, false, "git_diff_secret_preserved"
	}
	out := strings.Join(head, "\n") + "\n"
	if summary != "" {
		out += "\n" + summary + "\n"
	}
	n := len(rows)
	if len(stat) > 0 {
		n, out = len(stat)-1, out+"\n"+strings.Join(compactStatLines(stat), "\n")+"\n"
	} else {
		rows, out = append(rows, pluralCount(n, "file", "files")+" changed"), out+"\n"
	}
	if len(rows) > 0 {
		out += strings.Join(rows, "\n") + "\n"
	}
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, fmt.Sprintf("compressed git show (%d files)", n)
}
