// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

var (
	reGitLogCommit            = lazyre.New(`(?m)^commit\s+[0-9a-f]{40}`)
	reGitStatusHead           = lazyre.New(`(?m)^(?:On branch |HEAD detached at )`)
	reGitStatusAdvice         = lazyre.New(`^\s+\((?:use "git [^"]+" .*|fix conflicts and run "git [^"]+"|all conflicts fixed: run "git [^"]+")\)$`)
	reGitStatusDetached       = lazyre.New(`^HEAD detached (?:at|from) \S+$`)
	reGitStatusUnmerged       = lazyre.New(`^\t(both modified|both added|both deleted|added by us|added by them|deleted by us|deleted by them):\s+(.+)$`)
	reGitStatusNotice         = lazyre.New(`^(?:You have unmerged paths\.|All conflicts fixed but you are still merging\.|You are currently (?:rebasing|editing|bisecting|cherry-picking|reverting|splitting)\b.*|(?:interactive )?rebase in progress\b.*|You are in the middle of an? .*)$`)
	reGitStatusChangeLine     = lazyre.New(`^\t(modified|new file|deleted|renamed|copied|typechange):\s+(.+)$`)
	reGitStatusBranch         = lazyre.New(`^On branch (\S+)`)
	reGitStatusUpToDate       = lazyre.New(`^Your branch is up to date with '([^']+)'`)
	reGitStatusAhead          = lazyre.New(`^Your branch is ahead of '([^']+)' by (\d+) commit`)
	reGitStatusBehind         = lazyre.New(`^Your branch is behind '([^']+)' by (\d+) commit`)
	reGitStatusDiverged       = lazyre.New(`^Your branch and '([^']+)' have diverged`)
	reGitStatusDivergedDetail = lazyre.New(`^and have (\d+) and (\d+) different commits each`)
)

type gitStatusEntry struct {
	staged   byte
	unstaged byte
	path     string
}

// compressGitStatus squelches a clean working tree to one line, or compacts a
// dirty working tree to a short status format: branch line with tracking and
// ahead/behind counts, followed by XY status code rows for changed files.
// A detached HEAD and unmerged paths are converted too; merge/rebase notices
// stay verbatim, and any line not recognised keeps the whole output raw.
func compressGitStatus(input []byte) ([]byte, bool, string) {
	s := string(input)
	if !strings.Contains(s, "nothing to commit, working tree clean") {
		return compressDirtyGitStatus(input, s)
	}
	branch := ""
	for _, line := range strings.Split(s, "\n") {
		switch {
		case strings.TrimSpace(line) == "":
		case strings.HasPrefix(line, "On branch ") && branch == "":
			branch = line
		case strings.HasPrefix(line, "Your branch is up to date"):
		case line == "nothing to commit, working tree clean":
		default:
			return input, false, "git_status_extra_lines_preserved"
		}
	}
	if branch == "" {
		return input, false, "git_status_no_branch_preserved"
	}
	return []byte(fmt.Sprintf("%s (working tree clean)\n", branch)), true, "squelched clean working tree"
}

func compressDirtyGitStatus(input []byte, s string) ([]byte, bool, string) {
	branch := ""
	upstream := ""
	ahead := 0
	behind := 0
	section := ""
	var entries []gitStatusEntry
	var notices []string
	entryIndex := make(map[string]int)

	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.TrimSpace(line) == "":
		case reGitStatusDetached.MatchString(line) && branch == "" && len(entries) == 0:
			branch = line
		case reGitStatusNotice.MatchString(line):
			notices = append(notices, line)
		case strings.HasPrefix(line, "On branch ") && branch == "" && len(entries) == 0:
			m := reGitStatusBranch.FindStringSubmatch(line)
			if m == nil {
				return input, false, "git_status_extra_lines_preserved"
			}
			branch = m[1]
		case reGitStatusUpToDate.MatchString(line):
			m := reGitStatusUpToDate.FindStringSubmatch(line)
			upstream = m[1]
		case reGitStatusAhead.MatchString(line):
			m := reGitStatusAhead.FindStringSubmatch(line)
			upstream = m[1]
			ahead, _ = strconv.Atoi(m[2])
		case reGitStatusBehind.MatchString(line):
			m := reGitStatusBehind.FindStringSubmatch(line)
			upstream = m[1]
			behind, _ = strconv.Atoi(m[2])
		case reGitStatusDiverged.MatchString(line):
			m := reGitStatusDiverged.FindStringSubmatch(line)
			upstream = m[1]
			if i+1 < len(lines) && reGitStatusDivergedDetail.MatchString(lines[i+1]) {
				i++
				dm := reGitStatusDivergedDetail.FindStringSubmatch(lines[i])
				ahead, _ = strconv.Atoi(dm[1])
				behind, _ = strconv.Atoi(dm[2])
			}
		case reGitStatusAdvice.MatchString(line):
		case line == "Changes to be committed:":
			section = "staged"
		case line == "Changes not staged for commit:":
			section = "unstaged"
		case line == "Unmerged paths:":
			section = "unmerged"
		case line == "Untracked files:", line == "Ignored files:":
			section = "untracked"
		case section == "staged" && reGitStatusChangeLine.MatchString(line):
			m := reGitStatusChangeLine.FindStringSubmatch(line)
			code := gitStatusCode(m[1])
			if code == 0 {
				return input, false, "git_status_extra_lines_preserved"
			}
			entries = append(entries, gitStatusEntry{staged: code, unstaged: ' ', path: m[2]})
			entryIndex[m[2]] = len(entries) - 1
		case section == "unstaged" && reGitStatusChangeLine.MatchString(line):
			m := reGitStatusChangeLine.FindStringSubmatch(line)
			code := gitStatusCode(m[1])
			if code == 0 {
				return input, false, "git_status_extra_lines_preserved"
			}
			path := m[2]
			if idx, exists := entryIndex[path]; exists {
				entries[idx].unstaged = code
			} else {
				entries = append(entries, gitStatusEntry{staged: ' ', unstaged: code, path: path})
				entryIndex[path] = len(entries) - 1
			}
		case section == "unmerged" && reGitStatusUnmerged.MatchString(line):
			m := reGitStatusUnmerged.FindStringSubmatch(line)
			entries = append(entries, gitStatusEntry{staged: gitUnmergedCode[m[1]][0], unstaged: gitUnmergedCode[m[1]][1], path: m[2]})
		case section == "untracked" && strings.HasPrefix(line, "\t") && strings.TrimSpace(line) != "":
			path := strings.TrimSpace(line)
			entries = append(entries, gitStatusEntry{staged: '?', unstaged: '?', path: path})
		case strings.HasPrefix(line, "no changes added to commit"),
			strings.HasPrefix(line, "nothing added to commit but untracked files present"):
		default:
			return input, false, "git_status_extra_lines_preserved"
		}
	}
	if branch == "" || len(entries) == 0 {
		return input, false, "git_status_has_changes_preserved"
	}
	if len(lines) > gitStatusLargeMinLines {
		out := formatLargeGitStatus(branch, upstream, ahead, behind, notices, entries)
		if len(out) >= len(input) {
			return input, false, "no_compression_gain"
		}
		return out, true, fmt.Sprintf("compacted large git status (%d files)", len(entries))
	}
	var b strings.Builder
	b.WriteString(formatGitBranchHeader(branch, upstream, ahead, behind))
	b.WriteByte('\n')
	for _, n := range notices {
		b.WriteString(n)
		b.WriteByte('\n')
	}
	for _, e := range entries {
		b.WriteByte(e.staged)
		b.WriteByte(e.unstaged)
		b.WriteByte(' ')
		b.WriteString(e.path)
		b.WriteByte('\n')
	}
	out := []byte(b.String())
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return out, true, "compacted dirty git status"
}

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

func gitStatusCode(changeType string) byte {
	switch changeType {
	case "new file":
		return 'A'
	case "modified":
		return 'M'
	case "deleted":
		return 'D'
	case "renamed":
		return 'R'
	case "copied":
		return 'C'
	case "typechange":
		return 'T'
	default:
		return 0
	}
}

func formatGitBranchHeader(branch, upstream string, ahead, behind int) string {
	if upstream == "" {
		return "* " + branch
	}
	tracking := "* " + branch + "..." + upstream
	switch {
	case ahead > 0 && behind > 0:
		return fmt.Sprintf("%s [ahead %d, behind %d]", tracking, ahead, behind)
	case ahead > 0:
		return fmt.Sprintf("%s [ahead %d]", tracking, ahead)
	case behind > 0:
		return fmt.Sprintf("%s [behind %d]", tracking, behind)
	default:
		return tracking
	}
}

// gitUnmergedCode maps the long-form unmerged label to its XY status code.
var gitUnmergedCode = map[string]string{
	"both modified":   "UU",
	"both added":      "AA",
	"both deleted":    "DD",
	"added by us":     "AU",
	"added by them":   "UA",
	"deleted by us":   "DU",
	"deleted by them": "UD",
}

func isGitUnmerged(e gitStatusEntry) bool {
	for _, c := range gitUnmergedCode {
		if c[0] == e.staged && c[1] == e.unstaged {
			return true
		}
	}
	return false
}
