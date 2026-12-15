// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"path/filepath"
	"slices"
	"sort"

	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// readToolResults reads the transcripts under one root.
func readToolResults(root string, ids []string, lim readLimits) hookport.ToolResults {
	return readToolResultsIn([]string{root}, ids, lim)
}

// TranscriptRoots are the projects directories Claude Code transcripts live
// in, read by the honor check and by `downshift discover`: the
// one under CLAUDE_CONFIG_DIR when Claude Code runs with its own config
// directory (a second account, for example), then the default one under
// ~/.claude. Both are read because every instance writes to the same
// Downshift state, so a report run from one instance must still find the
// sessions of the other when its process carries that instance's variable.
func TranscriptRoots(home string, getenv func(string) string) []string {
	def := filepath.Join(home, ".claude", "projects")
	if dir := getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		if own := filepath.Join(dir, "projects"); filepath.Clean(own) != filepath.Clean(def) {
			return []string{own, def}
		}
	}
	return []string{def}
}

// WithRoots appends the extra roots that are not already listed.
func WithRoots(roots, extra []string) []string {
	out := append([]string(nil), roots...)
	for _, r := range extra {
		if r = filepath.Clean(r); !slices.ContainsFunc(out, func(o string) bool { return filepath.Clean(o) == r }) {
			out = append(out, r)
		}
	}
	return out
}

// listAllTranscripts lists the transcripts under every root, newest first.
// The reason is "" when any root was walked, else the first root's reason.
func listAllTranscripts(roots []string) ([]transcriptFile, string) {
	var all []transcriptFile
	reason, walked := "", false
	for _, root := range roots {
		files, why := listTranscripts(root)
		all = append(all, files...)
		if why == "" {
			walked = true
		} else if reason == "" {
			reason = why
		}
	}
	if walked {
		reason = ""
	}
	sort.Slice(all, func(i, j int) bool { return all[i].mtime.After(all[j].mtime) })
	return all, reason
}
