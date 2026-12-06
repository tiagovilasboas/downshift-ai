// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
)

// Stored digest of a large `git show <sha>` run once CCR has stored the raw
// output: commit header (`commit <sha>`, `Author:`, `Date:`, subject), patch
// totals `[N files +A -D]`, and one `path +A -D` row per changed file.
//
// It reuses parseGitLogPatch so every non-standard shape (gpg signatures,
// combined merge diffs, `git show <sha>:<path>` file dumps, truncated patches)
// fails safe and stays untouched. Small outputs (<= StoredDigestBudget bytes
// and <= gitPatchFilesShown files) and patches containing secret values also
// stay untouched.

// gitShowStoredDigest renders a large `git show` commit patch; false when
// input is small, carries a secret value, or is not a strict commit+patch.
func gitShowStoredDigest(input []byte) ([]byte, bool) {
	if reGitDiffSecretValue.Match(input) {
		return nil, false
	}
	commits, ok := parseGitLogPatch(string(input))
	if !ok || len(commits) == 0 {
		return nil, false
	}
	totalFiles := 0
	for _, c := range commits {
		totalFiles += len(c.files)
	}
	if len(input) <= StoredDigestBudget && totalFiles <= gitPatchFilesShown {
		return nil, false
	}
	var b strings.Builder
	for i, c := range commits {
		if i == gitLogDigestCommits {
			fmt.Fprintf(&b, "... +%d more commits\n", len(commits)-i)
			break
		}
		writeGitShowCommit(&b, c)
	}
	if b.Len() >= len(input) {
		return nil, false
	}
	return []byte(b.String()), true
}

func writeGitShowCommit(b *strings.Builder, c gitPatchCommit) {
	b.WriteString(c.commitLine + "\n")
	if c.authorLine != "" {
		b.WriteString(c.authorLine + "\n")
	}
	if c.dateLine != "" {
		b.WriteString(c.dateLine + "\n")
	}
	if c.entry.subject != "" {
		b.WriteString("    " + cutRunes(c.entry.subject, gitLogDigestWidth) + "\n")
	}
	add, del := 0, 0
	for _, f := range c.files {
		add += f.add
		del += f.del
	}
	if len(c.files) > 0 {
		fmt.Fprintf(b, "[%s +%d -%d]\n", pluralCount(len(c.files), "file", "files"), add, del)
	}
	for j, f := range c.files {
		if j == gitPatchFilesShown {
			fmt.Fprintf(b, "  ... +%s\n", pluralCount(len(c.files)-j, "more file", "more files"))
			break
		}
		b.WriteString("  " + f.row() + "\n")
	}
}
