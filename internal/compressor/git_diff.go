// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Git diff / show / stash list compressors.
//
// Principle: strip decoration that an agent never acts on, keep every
// change line and every hunk boundary. These compressors NEVER drop an added
// or removed line; they only remove noise (the "index <sha>..<sha> <mode>"
// line, the redundant "diff --git a/x b/x" header) and shrink unchanged
// context from the default 3 lines to 2 around each run of changes. Hunk
// headers (@@ ... @@) and file boundaries (---/+++) are always preserved so
// the diff stays apply-readable and the agent still sees where each change is.

var (
	// A unified diff starts with "diff --git a/<path> b/<path>".
	reGitDiffHeader = lazyre.New(`(?m)^diff --git a/.+ b/.+$`)
	// "index 1a2b3c4..5d6e7f8 100644" (or comma-separated merge SHAs) — pure provenance, safe to drop.
	reGitDiffIndex = lazyre.New(`^index [0-9a-f]+(?:,[0-9a-f]+)*\.\.[0-9a-f]+(?: [\d,.]+)?$`)
	// Hunk header: "@@ -12,7 +12,6 @@ optional context".
	reGitDiffHunk = lazyre.New(`(?m)^@@ -\d+(?:,\d+)? \+\d+(?:,\d+)? @@`)
	// Combined merge diff, non-patch metadata, and conflict marker patterns.
	reGitCombinedHeader = lazyre.New(`(?m)^diff --(?:cc|combined) .+$`)
	reGitCombinedHunk   = lazyre.New(`(?m)^@{3,} (?:-[\d,]+ )+\+\d+(?:,\d+)? @{3,}`)
	reGitConflictMarker = lazyre.New(`^(?:<<<<<<<|=======|>>>>>>>)(?: |$)`)
	// A git show transcript opens with a commit line.
	reGitShowCommit = lazyre.New(`^commit [0-9a-f]{7,64}\b`)
	// Lines that carry a secret and must never be summarised away even when
	// they sit in a stretch of unchanged context: a diff can show a key being
	// moved or printed. If one appears anywhere, the whole input is preserved.
	reGitDiffSecret = lazyre.New(`(?i)(secret|token|password|passwd|api[_-]?key|private[_-]?key|access[_-]?key|BEGIN [A-Z ]*PRIVATE KEY|aws_secret|bearer )`)
)

// isGitDiff reports whether input is a bare unified diff: it opens with a
// "diff --git a/.. b/.." header and every file section carries at least one
// hunk. A transcript that opens with a commit line is a git show, not a diff.
func isGitDiff(input []byte) bool {
	s := string(input)
	if !strings.HasPrefix(s, "diff --git a/") {
		return false
	}
	return reGitDiffHunk.Match(input)
}

// isGitShow reports whether input is a git show transcript: a commit metadata
// block followed by a unified/combined diff, rename/binary diff, or --stat block.
func isGitShow(input []byte) bool {
	if !reGitShowCommit.Match(input) {
		return false
	}
	if reGitDiffHeader.Match(input) {
		return reGitDiffHunk.Match(input) || reGitShowNonPatch.Match(input)
	}
	if reGitCombinedHeader.Match(input) {
		return reGitCombinedHunk.Match(input) || reGitShowNonPatch.Match(input)
	}
	_, ok, reason := compressGitShowNonPatch(input)
	return ok || reason == "no_compression_gain" || reason == "git_diff_secret_preserved"
}

// compressGitDiff strips index/diff-header decoration and trims unchanged
// context to contextLines around each change, preserving every +/- line, every
// hunk header and every file boundary. If the result is not strictly shorter,
// the raw input is returned.
func compressGitDiff(input []byte) ([]byte, bool, string) {
	if isGitStatOnly(input) {
		return compressGitStatOnly(input)
	}
	return compressPatch(input, false)
}

// compressGitShow keeps the commit metadata block verbatim (hash, author,
// date, message) and applies diff trimming, or compacts non-patch --stat /
// rename / binary commits.
func compressGitShow(input []byte) ([]byte, bool, string) {
	if !reGitDiffHunk.Match(input) && !reGitCombinedHunk.Match(input) {
		return compressGitShowNonPatch(input)
	}
	return compressPatch(input, true)
}

func compressPatch(input []byte, show bool) ([]byte, bool, string) {
	kind, tag := "git diff", "git_diff"
	if show {
		kind, tag = "git show", "git_show"
	}
	if reason, ok := gitDiffUnsafe(input); !ok {
		return input, false, reason
	}
	var out []byte
	reason := ""
	if reGitCombinedHeader.Match(input) {
		ctx := contextLines
		if len(input) > largeDiffBytes {
			ctx = largeContextLines
		}
		var b strings.Builder
		var hunk []string
		inHunk, stray := false, false
		emit := func() {
			for _, l := range trimContext(hunk, ctx) {
				b.WriteString(strings.TrimPrefix(l, "\x00") + "\n")
			}
			hunk, inHunk = hunk[:0], false
		}
		diffLines(input, func(line, role string) {
			switch {
			case role == "stray":
				stray = true
			case reGitDiffIndex.MatchString(line):
			case strings.HasPrefix(line, "diff --"), strings.HasPrefix(line, "@@"):
				if inHunk {
					emit()
				}
				inHunk = strings.HasPrefix(line, "@@")
				b.WriteString(line + "\n")
			case inHunk:
				if role != "context" && (line == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, `\ `)) {
					line = "\x00" + line
				}
				hunk = append(hunk, line)
			default:
				b.WriteString(line + "\n")
			}
		})
		if inHunk {
			emit()
		}
		if stray {
			return input, false, tag + "_unrecognized_structure_preserved"
		}
		out, reason = []byte(b.String()), "compressed git show (merge)"
	} else if sum, files, handled, r := summarizeLargeDiff(input, show); handled {
		if r != "" {
			return input, false, r
		}
		if len(sum) >= len(input) {
			return input, false, "no_compression_gain"
		}
		return sum, true, fmt.Sprintf("compressed %s (%d files)", kind, files)
	} else if u, files, ok := rewriteUnifiedDiff(input, show); !ok {
		return input, false, tag + "_unrecognized_structure_preserved"
	} else {
		out, reason = u, fmt.Sprintf("compressed %s (%d files)", kind, files)
	}
	if !changeLinesPreserved(input, out) {
		return input, false, tag + "_change_line_dropped_preserved"
	}
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return out, true, reason
}

// gitDiffUnsafe is the fail-open safety gate for the diff/show compressors.
// It returns (reason, false) when the input must be passed through unchanged.
//
// The compressors only ever drop unchanged context lines and the "index"
// provenance line; every change line, header, hunk header and commit line is
// kept verbatim (changeLinesPreserved verifies it). So a danger word
// (error/fail/panic/warning/...) on a line that is kept cannot be hidden, and
// it does not stop compaction: in a code diff such words are everywhere (an
// added `return fmt.Errorf(...)`, a file named errors.go, a commit message
// "fix failing test"). Two things still keep the whole input raw:
//   - a danger word on a stray line that is not part of the diff grammar (a
//     "warning:" or "fatal:" line git printed around the diff), because the
//     output is then about a failure, not only a diff;
//   - a secret-looking line among the context lines the compressor may drop,
//     so a key that sits in unchanged code is never summarised away.
//
// Owner decision, 2026-11-04: context lines are exempt from the danger gate.
// Widened 2026-11-10 to every line the compressor keeps verbatim, after real
// use showed 6 MB of git show and 1.2 MB of git diff kept raw by danger words
// on change lines and headers.
func gitDiffUnsafe(input []byte) (string, bool) {
	if diffStrayDanger(input) {
		return "git_diff_danger_word_preserved", false
	}
	secret := false
	diffLines(input, func(line, role string) {
		secret = secret || (role == "context" && reGitDiffSecretValue.MatchString(line))
	})
	if secret {
		return "git_diff_secret_preserved", false
	}
	return "", true
}

// reGitDiffHunkCounts reads the old and new line counts of a hunk header; an
// omitted count means 1.
var reGitDiffHunkCounts = lazyre.New(`^@@ -\d+(?:,(\d+))? \+\d+(?:,(\d+))? @@`)

// reGitDiffFileMeta is a file-level line between "diff --git" and the first
// hunk: ---/+++ paths, modes, renames, copies, similarity, binary notes.
var reGitDiffFileMeta = lazyre.New(`^(--- |\+\+\+ |old mode |new mode |mode |deleted file mode |new file mode |similarity index |dissimilarity index |rename from |rename to |copy from |copy to |Binary files )`)

// diffLines walks a diff and calls visit for every line with its role:
// "preamble" (before the first file header), "grammar" (headers, hunk
// headers, change lines), "context" (an unchanged line inside a hunk) or
// "stray" (anything else). Hunk headers declare how many old and new lines
// the body holds, so a line after the body is used up is stray.
func diffLines(input []byte, visit func(line, role string)) {
	oldSum, newLeft, parents, inDiff := 0, 0, 0, false
	for _, line := range strings.Split(strings.TrimSuffix(string(input), "\n"), "\n") {
		role := "stray"
		switch {
		case reGitDiffHeader.MatchString(line), reGitCombinedHeader.MatchString(line):
			inDiff, oldSum, newLeft, parents, role = true, 0, 0, 0, "grammar"
		case !inDiff:
			role = "preamble"
		case reGitDiffHunkCounts.MatchString(line), reGitCombinedHunk.MatchString(line):
			oldSum, newLeft, parents, role = 0, 0, 0, "grammar"
			for _, f := range strings.Fields(line)[1:] {
				if strings.HasPrefix(f, "@") {
					break
				}
				c := 1
				if _, a, ok := strings.Cut(f, ","); ok {
					c = hunkCount(a)
				}
				if strings.HasPrefix(f, "-") {
					oldSum, parents = oldSum+c, parents+1
				} else if strings.HasPrefix(f, "+") {
					newLeft = c
				}
			}
		case strings.HasPrefix(line, `\ `), reGitDiffIndex.MatchString(line), reGitDiffFileMeta.MatchString(line), line == "" && newLeft == 0:
			role = "grammar"
		case line == "" && newLeft > 0 && oldSum >= parents && parents > 0:
			oldSum, newLeft, role = oldSum-parents, newLeft-1, "context"
		case parents > 0 && len(line) >= parents:
			p := line[:parents]
			sp, plus, minus := strings.Count(p, " "), strings.Count(p, "+"), strings.Count(p, "-")
			if sp+plus+minus == parents && minus == 0 && newLeft > 0 && oldSum >= sp {
				oldSum, newLeft, role = oldSum-sp, newLeft-1, "grammar"
				if sp == parents && !reGitConflictMarker.MatchString(line[parents:]) {
					role = "context"
				}
			} else if sp+plus+minus == parents && minus > 0 && plus == 0 && oldSum >= parents-sp {
				oldSum, role = oldSum-(parents-sp), "grammar"
			}
		}
		visit(line, role)
	}
}

// reGitDiffSecretValue is a context line that holds a secret, not one that
// only names the idea: a secret-named key given a value (`token = x`,
// `"api_key": "x"`), a private key block, an AWS secret or a bearer token.
// Prose and identifiers such as "tokens saved" or TokenCount do not match.
var reGitDiffSecretValue = lazyre.New(`(?i)((secret|token|password|passwd|api[_-]?key|private[_-]?key|access[_-]?key)["']?\s*(:=|=|:)|BEGIN [A-Z ]*PRIVATE KEY|aws_secret|bearer [A-Za-z0-9._~+/-]{8,})`)

// hunkCount parses a hunk header count; empty means the default of 1.
func hunkCount(s string) int {
	if s == "" {
		return 1
	}
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

// changeLinesPreserved is the mutation-closure invariant: every added ("+"),
// removed ("-") or commit-metadata line of the raw diff must appear verbatim
// in the compacted output. Context lines (space-prefixed) and the dropped
// "index" provenance line are exempt; everything an agent acts on must
// survive. A single missing change line forces a byte-identical pass-through.
func changeLinesPreserved(input, out []byte) bool {
	have := map[string]int{}
	for _, l := range strings.Split(string(out), "\n") {
		have[l]++
	}
	combined := reGitCombinedHeader.Match(input)
	ok := true
	diffLines(input, func(l, role string) {
		if !ok || l == "" || role == "context" || strings.HasPrefix(l, `\ `) || reGitDiffIndex.MatchString(l) || strings.HasPrefix(l, "diff --git a/") || (!combined && role != "stray" && strings.HasPrefix(l, " ")) {
			return
		}
		if have[l] > 0 {
			have[l]--
			return
		}
		ok = false
	})
	return ok
}
