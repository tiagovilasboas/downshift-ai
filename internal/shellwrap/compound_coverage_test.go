// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package shellwrap

import (
	"errors"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Mutating or unsafe revision/pipe forms stay off the approval path; provably
// read-only revision and pipe forms now rewrite on approving/unknown-rules
// harnesses too.
func TestRevisionAndPipeFormsStayOffTheApprovalPath(t *testing.T) {
	checkOffTheApprovalPath(t, []string{
		"git show HEAD~1 --output=f",
		"git grep -O x HEAD~1",
		"git diff HEAD~1 --ext-diff",
		"go test ./... | grep FAIL | sort | head -5",
	})
	approving := rewritingHarness(t, true, true)
	unknown := rewritingHarness(t, false, true)
	for _, cmd := range []string{
		"git show HEAD~1 --stat",
		"git diff main^ --stat | head",
		"git log --oneline | grep fix | sort | head -5",
	} {
		if !execwrap.ReadOnly(cmd) {
			t.Errorf("ReadOnly(%q) = false, want true", cmd)
		}
		for _, h := range []string{approving, unknown} {
			withEnv(t, true, nil, true)
			if r := Handle(h, fakeShell{command: cmd}, ""); r.Rewrite == nil {
				t.Errorf("%s %q: not rewritten (skip %q)", h, cmd, r.Skip)
			}
		}
	}
}

// checkOffTheApprovalPath asserts each command is refused under the read-only
// limit and rewritten where the harness still asks the user.
func checkOffTheApprovalPath(t *testing.T, commands []string) {
	t.Helper()
	approving := rewritingHarness(t, true, true)
	unknown := rewritingHarness(t, false, true)
	plain := rewritingHarness(t, false, false)
	for _, command := range commands {
		if execwrap.ReadOnly(command) {
			t.Errorf("ReadOnly(%q) = true, want false", command)
		}
		for _, h := range []string{approving, unknown} {
			withEnv(t, true, nil, true)
			if r := Handle(h, fakeShell{command: command}, ""); r.Rewrite != nil || r.Skip != ReasonNotReadOnly {
				t.Errorf("%s %q: rewrite=%v skip=%q, want no rewrite and %q", h, command, r.Rewrite, r.Skip, ReasonNotReadOnly)
			}
		}
		withEnv(t, true, nil, true)
		if d := limitToReadOnly(true, decide(core.ShellPOSIX, command, never, true), command); d.Rewrite || d.Reason != ReasonNotReadOnly {
			t.Errorf("limitToReadOnly(%q) = %+v, want %q", command, d, ReasonNotReadOnly)
		}
		withEnv(t, true, nil, true)
		if r := Handle(plain, fakeShell{command: command}, "abc123"); r.Rewrite == nil {
			t.Errorf("%s %q: not rewritten (skip %q)", plain, command, r.Skip)
		}
	}
}

// ruleCase is a command and one deny or ask rule text that must stop it.
type ruleCase struct{ name, command, rule string }

// A deny or ask rule that matches the revision command or any pipe stage
// stops the rewrite.
func TestRevisionAndPipeFormsStoppedByUserRule(t *testing.T) {
	checkStoppedByRule(t, []ruleCase{
		{"revision suffix", "git show HEAD~1 --stat", "git show HEAD~1 --stat"},
		{"revision suffix before a pipe", "git show HEAD~1 --stat | head", "git show HEAD~1 --stat"},
		{"third pipe stage", "git log | grep fix | sort | head -5", "head -5"},
		{"middle pipe stage", "git log | grep fix | sort | head -5", "sort"},
		{"first pipe stage", "git log | grep fix | sort | head -5", "grep fix"},
		{"quoted argument", "git show 'HEAD~1;id'", "git show 'HEAD~1;id'"},
	})
}

// checkStoppedByRule asserts the rule blocks each command, and that the
// command is rewritten with no rule.
func checkStoppedByRule(t *testing.T, cases []ruleCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withEnv(t, true, nil, true)
			blocked := func(text string) bool { return text == c.rule }
			d := decide(core.ShellPOSIX, c.command, blocked, true)
			if d.Rewrite || execwrap.SkipReason(d, c.command) != execwrap.SkipDenied {
				t.Fatalf("decision %+v, want blocked_by_user_rules", d)
			}
			withEnv(t, true, nil, true)
			if d := decide(core.ShellPOSIX, c.command, never, true); !d.Rewrite {
				t.Fatalf("with no rule %q is rewritten: %+v", c.command, d)
			}
		})
	}
}

// quotedRuleCase is a command under the harness's deny and ask rules; skip is
// the expected skip code, empty when the command must be rewritten.
type quotedRuleCase struct {
	name, command string
	rules         []string
	skip          string
}

// A revision suffix is emitted quoted, so it is on the quoted path: a deny or
// ask rule holding a quote that can apply to git keeps it unwrapped. Three
// plain pipe stages are not on that path.
func TestRevisionAndPipeFormsUnderQuotedRules(t *testing.T) {
	gitRule := []string{`Bash(git commit -m "wip")`}
	checkUnderQuotedRules(t, []quotedRuleCase{
		{"quoted rule on git, revision suffix", "git show HEAD~1", gitRule, ReasonQuotedRule},
		{"quoted rule on git, revision suffix before a pipe", "git diff main^ | head", gitRule, ReasonQuotedRule},
		{"quoted rule on another program", "git show HEAD~1", []string{`Bash(npm run "a b")`}, ""},
		{"three plain stages are off the quoted path", "git log | grep fix | sort | head", gitRule, ""},
		{"a quoted pattern in a stage is on it", "git log | grep 'a b' | sort | head", gitRule, ReasonQuotedRule},
	})
	withEnv(t, true, nil, true)
	if r := Handle("claude-code", ruledShell{command: "git show HEAD~1", err: errors.New("unreadable")}, ""); r.Rewrite != nil || r.Skip != ReasonQuotedRule {
		t.Errorf("unreadable rules: rewrite=%v skip=%q, want %q", r.Rewrite, r.Skip, ReasonQuotedRule)
	}
}

// checkUnderQuotedRules runs each command through the hook of a harness whose
// rules can be read.
func checkUnderQuotedRules(t *testing.T, cases []quotedRuleCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withEnv(t, true, nil, true)
			r := Handle("claude-code", ruledShell{command: c.command, rules: c.rules}, "")
			if r.Skip != c.skip || (r.Rewrite != nil) != (c.skip == "") {
				t.Fatalf("rewrite=%v skip=%q, want skip %q", r.Rewrite, r.Skip, c.skip)
			}
		})
	}
}
