// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
)

// Stored digest of `git log -p`: each commit as its one line (hash, refs,
// subject) with the totals of its patch, then one row per changed file with
// its added and removed line counts. Like the other log digests it prints
// only once CCR stored the raw output, so every hunk comes back with
// `downshift retrieve`. Any line outside the commit header, the message and a
// "diff --git" section (git_log_patch_section.go) keeps the run out of this
// digest, and so does a combined diff (diff --cc), whose lines count
// differently.

// gitPatchFilesShown is how many file rows one commit prints; the rest count.
const gitPatchFilesShown = 12

type gitPatchFile struct {
	path, renamedFrom string
	add, del          int
	binary, binPatch  bool
	newF, delF        bool
	modeChange        bool
	// inHunk is set at the first "@@"; oldLeft and newLeft are the lines the
	// open hunk still announces.
	inHunk           bool
	oldLeft, newLeft int
}

type gitPatchCommit struct {
	commitLine string
	authorLine string
	dateLine   string
	entry      gitLogEntry
	files      []*gitPatchFile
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
	switch {
	case f.newF:
		s += " (new)"
	case f.delF:
		s += " (deleted)"
	case f.renamedFrom != "":
		s += " (renamed from " + f.renamedFrom + ")"
	case f.modeChange && f.add == 0 && f.del == 0 && !f.binary:
		s += " (mode changed)"
	}
	return s
}

// parseGitLogPatch reads a default-format log whose commits carry patches.
// It reports false when a line fits none of the parts, a file section does
// not close whole (gitPatchFile.done), or no commit has one.
func parseGitLogPatch(s string) ([]gitPatchCommit, bool) {
	var commits []gitPatchCommit
	var file *gitPatchFile
	inMessage, patches := false, false
	for _, line := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
		if m := reGitLogCommitLine.FindStringSubmatch(line); m != nil {
			if file != nil && !file.done() {
				return nil, false
			}
			commits = append(commits, gitPatchCommit{
				commitLine: line,
				entry:      gitLogEntry{hash: m[1][:gitLogShortHash], decor: m[2]},
			})
			file, inMessage = nil, false
			continue
		}
		if len(commits) == 0 || strings.HasPrefix(line, "diff --cc ") || strings.HasPrefix(line, "diff --combined ") {
			return nil, false
		}
		cur := &commits[len(commits)-1]
		if strings.HasPrefix(line, "diff --git ") {
			if file != nil && !file.done() {
				return nil, false
			}
			file = newGitPatchFile(line[len("diff --git "):])
			cur.files = append(cur.files, file)
			patches = true
			continue
		}
		if file != nil {
			if !file.read(line) {
				return nil, false
			}
			continue
		}
		switch {
		case !inMessage && strings.HasPrefix(line, "Author: "):
			cur.entry.author = true
			cur.authorLine = line
		case !inMessage && strings.HasPrefix(line, "Date:   "):
			cur.dateLine = line
		case !inMessage && strings.HasPrefix(line, "Merge: "):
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
	if file != nil && !file.done() {
		return nil, false
	}
	for _, c := range commits {
		if !c.entry.author {
			return nil, false
		}
	}
	return commits, patches
}
