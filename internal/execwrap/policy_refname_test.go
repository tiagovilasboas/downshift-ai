// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestGitRefTildeCaret(t *testing.T) {
	const q, u = ReasonAllowlistedQuoted, ReasonUnsafeChar
	checkShapes(t, []shapeCase{
		{name: "ancestor by count", cmd: "git show HEAD~2", want: w + "'git' 'show' 'HEAD~2'", reason: q, wantSegment: "git show HEAD~2", readOnly: true},
		{name: "measured shape: ancestor into head", cmd: "git show HEAD~1 --stat | head", want: w + "'git' 'show' 'HEAD~1' '--stat' | head", reason: q, readOnly: true},
		{name: "first parent", cmd: "git diff main^ --stat", want: w + "'git' 'diff' 'main^' '--stat'", reason: q, readOnly: true},
		{name: "repeated parents", cmd: "git diff HEAD^^ HEAD", want: w + "'git' 'diff' 'HEAD^^' 'HEAD'", reason: q, readOnly: true},
		{name: "numbered parent", cmd: "git show HEAD^2~3", want: w + "'git' 'show' 'HEAD^2~3'", reason: q, readOnly: true},
		{name: "a range", cmd: "git log main~3..HEAD^ --oneline", want: w + "'git' 'log' 'main~3..HEAD^' '--oneline'", reason: q, readOnly: true},
		{name: "a path at a revision", cmd: "git show HEAD~1:internal/x.go", want: w + "'git' 'show' 'HEAD~1:internal/x.go'", reason: q, readOnly: true},
		{name: "the @ shorthand", cmd: "git show @~1", want: w + "'git' 'show' '@~1'", reason: q, readOnly: true},
		{name: "after a cd", cmd: "cd pkg && git diff HEAD~1", want: "cd pkg && " + w + "'git' 'diff' 'HEAD~1'", reason: q, readOnly: true},
		{name: "in a chain", cmd: "git show HEAD~1 --stat && go test ./...", want: w + "'git' 'show' 'HEAD~1' '--stat' && " + w + "go test ./...", reason: q},
		{name: "a quoted revision stays one literal word", cmd: "git show 'HEAD~1;id'", want: w + "'git' 'show' 'HEAD~1;id'", reason: q, readOnly: true},
		{name: "a semicolon ends the revision word", cmd: "git show HEAD~1;id", want: w + "'git' 'show' 'HEAD~1';id", reason: q, wantSegment: "id"},

		{name: "leading tilde", cmd: "git show ~1", reason: u, stage: StageTilde},
		{name: "leading caret", cmd: "git show ^main", reason: u, stage: StageCaret},
		{name: "tilde after a colon", cmd: "git show HEAD:~x", reason: u, stage: StageTilde},
		{name: "tilde after an equals sign", cmd: "git log --since=~x", reason: u, stage: StageTilde},
		{name: "parent shorthand with a bang", cmd: "git show abc123^!", reason: u, stage: StageCaret},
		{name: "peel to a type", cmd: "git show HEAD^{tree}", reason: u, stage: StageGlob},
		{name: "reflog entry", cmd: "git show HEAD@{1}", reason: u, stage: StageGlob},
		{name: "home directory on a git option", cmd: "git -C ~/p status", reason: u, stage: StageTilde},
		{name: "home directory on another command", cmd: "cat ~/f", reason: u, stage: StageTilde},
		{name: "mid-word tilde on another command", cmd: "cat a~1", reason: u, stage: StageTilde},
		{name: "mid-word caret on another command", cmd: "go test -run A^B ./...", reason: u, stage: StageCaret},
		{name: "the subcommand itself", cmd: "git show~1", reason: u, stage: StageTilde},
		{name: "in a leading assignment", cmd: "X=a~1 git show HEAD", reason: u, stage: StageTilde},
		{name: "substitution after the suffix", cmd: "git show HEAD~$(id)", reason: u, stage: StageSubstitution},
		{name: "variable after the suffix", cmd: "git show HEAD~$N", reason: u, stage: StageVariable},
		{name: "redirect to a file", cmd: "git show HEAD~1 > out.txt", reason: u, stage: StageRedirect},
		{name: "guarded program after it", cmd: "git show HEAD~1 && rm -rf x", reason: ReasonGuardedSegment},
	})
}

// The plain lexer still refuses both bytes: only decideQuoted asks for them.
func TestLexQuotedRefusesRevisionSuffixes(t *testing.T) {
	for cmd, bad := range map[string]int{"git show HEAD~1": 13, "git diff main^": 13} {
		if _, got := lexQuoted(cmd); got != bad {
			t.Errorf("lexQuoted(%q) bad = %d, want %d", cmd, got, bad)
		}
		words, got := lexWords(cmd, true)
		if got >= 0 || len(words) != 3 || !words[2].ref || words[0].ref {
			t.Errorf("lexWords(%q, refs) = %+v, %d; want three words, the last a revision", cmd, words, got)
		}
		if firstRefused(cmd) != bad {
			t.Errorf("firstRefused(%q) = %d, want %d: a skip is still classified by the byte", cmd, firstRefused(cmd), bad)
		}
	}
}
