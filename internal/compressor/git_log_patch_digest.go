// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Stored digest of `git log -p`: each commit as its one line (hash, refs,
// subject) with the totals of its patch, then one row per changed file with
// its added and removed line counts. Like the other log digests it prints
// only once CCR stored the raw output, so every hunk comes back with
// `downshift retrieve`. Any line outside the commit header, the message and a
// "diff --git" section keeps the run out of this digest.

// gitPatchFilesShown is how many file rows one commit prints; the rest count.
const gitPatchFilesShown = 12

// reGitPatchFile opens a file section of a patch: "diff --git a/X b/Y".
var reGitPatchFile = lazyre.New(`^diff --git a/(.+) b/(.+)$`)

type gitPatchFile struct {
	path       string
	add, del   int
	binary     bool
	newF, delF bool
	inHunk     bool
}

type gitPatchCommit struct {
	entry gitLogEntry
	files []*gitPatchFile
}

// gitLogPatchDigest renders a `git log -p` run; false when input is not one.
func gitLogPatchDigest(input []byte) ([]byte, bool) {
	commits, ok := parseGitLogPatch(string(input))
	if !ok {
		return nil, false
	}
	var b strings.Builder
	for i, c := range commits {
		if i == gitLogDigestCommits {
			fmt.Fprintf(&b, "... +%d more commits\n", len(commits)-i)
			break
		}
		add, del := 0, 0
		for _, f := range c.files {
			add += f.add
			del += f.del
		}
		b.WriteString(cutRunes(c.entry.line(), gitLogDigestWidth))
		if len(c.files) > 0 {
			fmt.Fprintf(&b, " [%s +%d -%d]", pluralCount(len(c.files), "file", "files"), add, del)
		}
		b.WriteString("\n")
		for j, f := range c.files {
			if j == gitPatchFilesShown {
				fmt.Fprintf(&b, "  ... +%s\n", pluralCount(len(c.files)-j, "more file", "more files"))
				break
			}
			b.WriteString("  " + f.row() + "\n")
		}
	}
	return []byte(b.String()), true
}

func (f *gitPatchFile) row() string {
	s := f.path
	switch {
	case f.binary:
		s += " binary"
	default:
		s += fmt.Sprintf(" +%d -%d", f.add, f.del)
	}
	if f.newF {
		s += " (new)"
	} else if f.delF {
		s += " (deleted)"
	}
	return s
}

// parseGitLogPatch reads a default-format log whose commits carry patches.
// It reports false when a line fits none of the parts, or no commit has one.
func parseGitLogPatch(s string) ([]gitPatchCommit, bool) {
	var commits []gitPatchCommit
	var file *gitPatchFile
	inMessage, patches := false, false
	for _, line := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
		if m := reGitLogCommitLine.FindStringSubmatch(line); m != nil {
			commits = append(commits, gitPatchCommit{entry: gitLogEntry{hash: m[1][:gitLogShortHash], decor: m[2]}})
			file, inMessage = nil, false
			continue
		}
		if len(commits) == 0 {
			return nil, false
		}
		cur := &commits[len(commits)-1]
		if m := reGitPatchFile.FindStringSubmatch(line); m != nil {
			file = &gitPatchFile{path: m[2]}
			cur.files = append(cur.files, file)
			patches = true
			continue
		}
		if file != nil {
			file.read(line)
			continue
		}
		switch {
		case !inMessage && strings.HasPrefix(line, "Author: "):
			cur.entry.author = true
		case !inMessage && (strings.HasPrefix(line, "Merge: ") || strings.HasPrefix(line, "Date:   ")):
		case line == "":
			inMessage = true
		case inMessage && strings.HasPrefix(line, "    "):
			if cur.entry.subject == "" {
				cur.entry.subject = line[4:]
			}
		default:
			return nil, false
		}
	}
	for _, c := range commits {
		if !c.entry.author {
			return nil, false
		}
	}
	return commits, patches
}

// read counts one line of a file section; the ---/+++ names count only
// before the first hunk, where an added "++ x" line cannot be.
func (f *gitPatchFile) read(line string) {
	switch {
	case strings.HasPrefix(line, "@@"):
		f.inHunk = true
	case !f.inHunk && (strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "--- ")):
	case strings.HasPrefix(line, "+"):
		f.add++
	case strings.HasPrefix(line, "-"):
		f.del++
	case strings.HasPrefix(line, "Binary files "):
		f.binary = true
	case strings.HasPrefix(line, "new file mode"):
		f.newF = true
	case strings.HasPrefix(line, "deleted file mode"):
		f.delF = true
	}
}
