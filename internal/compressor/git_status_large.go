// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
)

const (
	gitStatusLargeMinLines = 30
	gitStatusHeadPerGroup  = 5
)

func formatLargeGitStatus(branch, upstream string, ahead, behind int, notices []string, entries []gitStatusEntry) []byte {
	var staged, unstaged, untracked, unmerged []gitStatusEntry
	for _, e := range entries {
		if isGitUnmerged(e) {
			unmerged = append(unmerged, e)
			continue
		}
		if e.staged == '?' && e.unstaged == '?' {
			untracked = append(untracked, e)
			continue
		}
		if e.staged != ' ' && e.staged != '?' {
			staged = append(staged, e)
		}
		if e.unstaged != ' ' && e.unstaged != '?' {
			unstaged = append(unstaged, e)
		}
	}
	var b strings.Builder
	b.WriteString(formatGitBranchHeader(branch, upstream, ahead, behind))
	b.WriteByte('\n')
	for _, n := range notices {
		b.WriteString(n)
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "Summary: %d staged, %d unstaged, %d untracked\n", len(staged), len(unstaged), len(untracked))
	if len(unmerged) > 0 {
		// Conflicts are never cut to a head: every one is listed.
		fmt.Fprintf(&b, "Unmerged (%d):\n", len(unmerged))
		for _, e := range unmerged {
			fmt.Fprintf(&b, "  %c%c %s\n", e.staged, e.unstaged, e.path)
		}
	}
	writeStatusGroup(&b, "Staged", staged)
	writeStatusGroup(&b, "Unstaged", unstaged)
	writeStatusGroup(&b, "Untracked", untracked)
	return []byte(b.String())
}

func writeStatusGroup(b *strings.Builder, label string, group []gitStatusEntry) {
	if len(group) == 0 {
		return
	}
	fmt.Fprintf(b, "%s (%d):\n", label, len(group))
	limit := len(group)
	if limit > gitStatusHeadPerGroup {
		limit = gitStatusHeadPerGroup
	}
	for _, e := range group[:limit] {
		fmt.Fprintf(b, "  %c%c %s\n", e.staged, e.unstaged, e.path)
	}
	if len(group) > limit {
		fmt.Fprintf(b, "  ... (+%d more)\n", len(group)-limit)
	}
}
