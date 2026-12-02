// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Stored digests for the two listings that grow with a repository's age:
// `git log --oneline` (also --graph) and `git branch -a`. Like the ESLint
// digest they print only once CCR stored the raw output, so what they cut
// (older commits, long subjects, remote branches that have a local twin)
// comes back with `downshift retrieve`.
const (
	// gitLogDigestCommits is how many recent commits the log digest prints:
	// the window an agent reads a log for. Older ones are counted.
	gitLogDigestCommits = 10
	// gitLogDigestWidth cuts a long line: the hash and the start of the
	// subject identify a commit.
	gitLogDigestWidth = 72
	// gitBranchDigestMin is the smallest listing that gets a digest; a short
	// one prints whole through the lossless rewrite.
	gitBranchDigestMin    = 20
	gitBranchDigestLocal  = 50
	gitBranchDigestRemote = 6
)

// reGitLogOneline matches a `--oneline` line, with the `--graph` rail in front.
var reGitLogOneline = lazyre.New(`^[|\\/ *_.-]*[0-9a-f]{7,64}(?: .*)?$`)

// reGitGraphRail matches a `--graph` connector line that holds no commit.
var reGitGraphRail = lazyre.New(`^[|\\/ *_.-]+$`)

// gitLogOnelineDigest keeps the first gitLogDigestCommits commits of a
// one-line log, each cut to gitLogDigestWidth, and counts the rest. Any line
// of another shape (a default-format log, a patch) is not a one-line log.
func gitLogOnelineDigest(input []byte) ([]byte, bool) {
	lines := commandLines(input)
	commits := 0
	for _, l := range lines {
		switch {
		case reGitLogOneline.MatchString(l):
			commits++
		case reGitGraphRail.MatchString(l):
		default:
			return gitLogFullDigest(input)
		}
	}
	if commits <= gitLogDigestCommits {
		return nil, false
	}
	var b strings.Builder
	shown := 0
	for _, l := range lines {
		if reGitLogOneline.MatchString(l) {
			if shown == gitLogDigestCommits {
				break
			}
			shown++
		}
		b.WriteString(cutRunes(l, gitLogDigestWidth) + "\n")
	}
	fmt.Fprintf(&b, "... +%d more commits\n", commits-shown)
	return []byte(b.String()), true
}

// cutRunes shortens s to at most n runes, ending in "..." when it cut.
func cutRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimRight(string(r[:n-3]), " ") + "..."
}

// gitBranchListDigest prints the local branches (the first
// gitBranchDigestLocal, plus the current one) and, of the remote branches,
// only those with no local branch of the same name: the first
// gitBranchDigestRemote of them and a count. Only a listing with remote
// branches and at least gitBranchDigestMin lines gets one; a local-only or
// verbose listing (-v, -vv) is not a plain name list and is left alone.
func gitBranchListDigest(input []byte) ([]byte, bool) {
	lines := commandLines(input)
	if len(lines) < gitBranchDigestMin {
		return nil, false
	}
	var locals, remotes []string
	localSet := map[string]bool{}
	remoteNames := map[string]bool{}
	for _, l := range lines {
		if len(l) < 3 || (l[:2] != "* " && l[:2] != "+ " && l[:2] != "  ") {
			return nil, false
		}
		body := l[2:]
		rest, isRemote := strings.CutPrefix(body, "remotes/")
		if !isRemote {
			if l[0] == '*' && strings.HasPrefix(body, "(") && strings.HasSuffix(body, ")") {
				locals = append(locals, l) // a detached HEAD: kept, names no branch
				continue
			}
			if strings.HasPrefix(body, "(") || strings.ContainsRune(body, ' ') {
				return nil, false // -v: not a plain name list
			}
			locals = append(locals, l)
			localSet[body] = true
			continue
		}
		if strings.Contains(rest, " -> ") {
			continue // the remote HEAD alias
		}
		remote, _, ok := strings.Cut(rest, "/")
		if !ok || strings.ContainsRune(rest, ' ') {
			return nil, false
		}
		remoteNames[remote] = true
		remotes = append(remotes, rest)
	}
	if len(remotes) == 0 {
		return nil, false
	}
	var b strings.Builder
	for i, l := range locals {
		if i < gitBranchDigestLocal || l[0] == '*' {
			b.WriteString(l + "\n")
		}
	}
	if len(locals) > gitBranchDigestLocal {
		fmt.Fprintf(&b, "... +%d more local branches\n", len(locals)-gitBranchDigestLocal)
	}
	var only []string
	for _, r := range remotes {
		_, name, _ := strings.Cut(r, "/")
		if localSet[name] {
			continue
		}
		if len(remoteNames) == 1 {
			r = name
		}
		only = append(only, r)
	}
	if len(only) > 0 {
		fmt.Fprintf(&b, "remote-only (%d):\n", len(only))
		for i, o := range only {
			if i == gitBranchDigestRemote {
				fmt.Fprintf(&b, "  ... +%d more\n", len(only)-i)
				break
			}
			b.WriteString("  " + o + "\n")
		}
	}
	return []byte(b.String()), true
}
