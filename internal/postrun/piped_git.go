// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Safe read-only mixed git chain classification for postrun: chains such as
// `git status && git diff`, `git branch --show-current && git status`, or
// `git rev-parse --short HEAD && git log --oneline -20 | grep feat` classify
// as the final compactible git family instead of falling through to generic
// `other`. Mutating git subcommands, write flags, and non-git segments stay
// unclassified.

// readonlyGitChainFamily returns the final segment's family when every segment
// in a multi-segment chain is a read-only git inspection command and the final
// segment is a compactible git family.
func readonlyGitChainFamily(segs []string) (execwrap.Family, []string, bool) {
	if len(segs) < 2 {
		return execwrap.FamilyNone, nil, false
	}
	var lastFam execwrap.Family
	var lastArgv []string
	for _, seg := range segs {
		fam, argv, valid := extractSegmentFamily(seg)
		if !valid || !isReadOnlyGitSegment(seg, fam, argv) {
			return execwrap.FamilyNone, nil, false
		}
		lastFam, lastArgv = fam, argv
	}
	if !grepFilterGitFamilies[lastFam] && !lineRecordFamilies[lastFam] {
		return execwrap.FamilyNone, nil, false
	}
	return lastFam, lastArgv, true
}

func isReadOnlyGitSegment(seg string, fam execwrap.Family, argv []string) bool {
	if len(argv) < 2 || argv[0] != "git" {
		return false
	}
	if grepFilterGitFamilies[fam] {
		return !hasGitWriteFlag(argv[1:])
	}
	clean := strings.TrimSpace(seg)
	clean = strings.TrimSuffix(clean, " 2>&1")
	clean = strings.TrimSuffix(clean, " 2>/dev/null")
	return execwrap.ReadOnly(strings.TrimSpace(clean))
}

func hasGitWriteFlag(args []string) bool {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		bare := strings.TrimLeft(a, "-")
		for _, flag := range []string{"output", "ext-diff", "textconv"} {
			if bare == flag || strings.HasPrefix(bare, flag+"=") {
				return true
			}
		}
	}
	return false
}
