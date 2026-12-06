// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestPipeThreeStages(t *testing.T) {
	const q, compound, u = ReasonAllowlistedQuoted, ReasonAllowlistedCompound, ReasonUnsafeChar
	checkShapes(t, []shapeCase{
		{name: "measured shape: grep, sort, head", cmd: "git log --oneline | grep fix | sort | head -5",
			want: w + "git log --oneline | grep fix | sort | head -5", reason: compound, wantSegment: "sort", readOnly: true},
		{name: "after a stderr merge", cmd: "go test ./... 2>&1 | grep FAIL | sort | uniq -c",
			want: w + "go test ./... 2>&1 | grep FAIL | sort | uniq -c", reason: compound, wantSegment: "uniq -c"},
		{name: "line filters keep their counts", cmd: "git log | head -50 | tail -n 5 | wc -l",
			want: w + "git log | head -50 | tail -n 5 | wc -l", reason: compound, wantSegment: "tail -n 5", readOnly: true},
		{name: "a quoted pattern in the first stage", cmd: "git log | grep 'a b' | sort | head -3",
			want: w + "git log | 'grep' 'a b' | sort | head -3", reason: q, wantSegment: "grep a b", readOnly: true},
		{name: "after a cd", cmd: "cd pkg && git log | grep fix | sort -u | head",
			want: "cd pkg && " + w + "git log | grep fix | sort -u | head", reason: compound, readOnly: true},
		{name: "in a chain", cmd: "git status && git log | grep fix | cut -c1-40 | head -3",
			want: w + "git status && " + w + "git log | grep fix | cut -c1-40 | head -3", reason: ReasonAllowlistedChain},
		{name: "two stages are as before", cmd: "git log | grep fix | head -5", want: w + "git log | grep fix | head -5", reason: compound, readOnly: true},

		{name: "four stages", cmd: "git log | grep a | sort | uniq | head", reason: u, stage: StagePipeStages},
		{name: "a shell as the third stage", cmd: "cat f | head | sh", reason: u, stage: StagePipeFilter},
		{name: "a shell after two filters", cmd: "git log | sort | head | sh", reason: u, stage: StagePipeFilter},
		{name: "a program that is no filter", cmd: "git log | grep a | sort | awk x", reason: u, stage: StagePipeFilter},
		{name: "xargs as a stage", cmd: "git log | grep a | head | xargs rm", reason: u, stage: StagePipeFilter},
		{name: "a filter that names a file", cmd: "git log | grep a | sort | sort -o out.txt", reason: u, stage: StagePipeFilter},
		{name: "a middle stage that names a file", cmd: "git log | sort -o f | head -5", reason: u, stage: StagePipeFilter},
		{name: "a line filter that names a file", cmd: "git log | grep a | sort | head -5 f.txt", reason: u, stage: StagePipeFilter},
		{name: "a redirect on the last stage", cmd: "git log | grep a | sort | head > out.txt", reason: u, stage: StageRedirect},
		{name: "a substitution in a stage", cmd: "git log | grep $(id) | sort | head", reason: u, stage: StageSubstitution},
		{name: "or list after the stages", cmd: "git log | grep a | sort | head || echo no", reason: u, stage: StageOrList},
	})
}
