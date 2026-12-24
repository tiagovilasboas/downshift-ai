// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package shellwrap

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// shapedShell is a RewriteAdapter that also reports the call's background
// flag, whether the harness will prompt the user, and whether it reviewed the
// call's input before the hook ran.
type shapedShell struct {
	fakeShell
	background bool
	unprompted bool
	reviewed   bool
}

func (s shapedShell) ShellRunsInBackground() bool  { return s.background }
func (s shapedShell) ShellPromptsSuppressed() bool { return s.unprompted }
func (s shapedShell) ShellInputReviewed() bool     { return s.reviewed }

// shapedAdvice is an AdviseAdapter with the same two reports.
type shapedAdvice struct {
	command    string
	background bool
	unprompted bool
}

func (s shapedAdvice) ShellCommand() (string, bool)  { return s.command, true }
func (s shapedAdvice) ShellBlocked(string) bool      { return false }
func (s shapedAdvice) AdviseMessage(w string) string { return w }
func (s shapedAdvice) ShellRunsInBackground() bool   { return s.background }
func (s shapedAdvice) ShellPromptsSuppressed() bool  { return s.unprompted }

// A harness that runs calls without asking (bypassPermissions, dontAsk) has
// only its deny rules, which may not match the rewritten command, so only one
// read-only command is wrapped. A background call is never wrapped: the
// compactor holds output until exit.
func TestHandleRewriteHonoursCallShape(t *testing.T) {
	plain := rewritingHarness(t, false, false) // claude-code
	cases := []struct {
		name       string
		command    string
		background bool
		unprompted bool
		rewrite    bool
		skip       string
	}{
		{"unprompted mutating gh", "gh pr merge 12 --squash", false, true, false, ReasonNotReadOnly},
		{"unprompted test runner", "go test ./...", false, true, false, ReasonNotReadOnly},
		{"unprompted chain", "go version ; go vet ./...", false, true, false, ReasonNotReadOnly},
		{"unprompted read-only git", "git status", false, true, true, ""},
		{"prompting test runner", "go test ./...", false, false, true, ""},
		{"prompting mutating gh still reaches the prompt wrapped", "gh pr merge 12 --squash", false, false, true, ""},
		{"background test runner", "go test ./...", true, false, false, ReasonBackground},
		{"background read-only git", "git status", true, false, false, ReasonBackground},
		{"background and unprompted", "go test ./...", true, true, false, ReasonBackground},
		{"background unallowlisted keeps its own reason", "vim x", true, false, false, "not_allowlisted"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withEnv(t, true, nil, true)
			ev := shapedShell{fakeShell: fakeShell{command: c.command}, background: c.background, unprompted: c.unprompted}
			r := Handle(plain, ev, "")
			if !r.IsShell {
				t.Fatal("IsShell = false")
			}
			if (r.Rewrite != nil) != c.rewrite {
				t.Fatalf("rewrite = %v, want %v (result %+v)", r.Rewrite, c.rewrite, r)
			}
			if r.Skip != c.skip {
				t.Fatalf("skip = %q, want %q", r.Skip, c.skip)
			}
		})
	}
}

// A harness that reviewed the call's input before the hook ran can refuse the
// call once the hook changes it, read-only or not, so nothing is wrapped.
// WouldRewriteEvent gives the same answer: the post-run cut then takes the call.
func TestHandleRewriteLeavesReviewedInput(t *testing.T) {
	plain := rewritingHarness(t, false, false) // claude-code
	cases := []struct {
		name string
		ev   shapedShell
		skip string
	}{
		{"read-only git", shapedShell{fakeShell: fakeShell{command: "git status"}, reviewed: true}, ReasonReviewed},
		{"test runner", shapedShell{fakeShell: fakeShell{command: "go test ./..."}, reviewed: true}, ReasonReviewed},
		{"chain", shapedShell{fakeShell: fakeShell{command: "go version ; go vet ./..."}, reviewed: true}, ReasonReviewed},
		{"background keeps its own reason", shapedShell{fakeShell: fakeShell{command: "git status"}, background: true, reviewed: true}, ReasonBackground},
		{"unallowlisted keeps its own reason", shapedShell{fakeShell: fakeShell{command: "vim x"}, reviewed: true}, "not_allowlisted"},
		{"not reviewed", shapedShell{fakeShell: fakeShell{command: "git status"}}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withEnv(t, true, nil, true)
			r := Handle(plain, c.ev, "")
			if !r.IsShell || r.Skip != c.skip || (r.Rewrite != nil) != (c.skip == "") {
				t.Fatalf("result = %+v, want skip %q", r, c.skip)
			}
			if got := WouldRewriteEvent(plain, c.ev); got != (c.skip == "") {
				t.Fatalf("WouldRewriteEvent = %v with skip %q", got, c.skip)
			}
		})
	}
}

// The advise path applies the same two checks: the model would retry the
// wrapped form in the foreground, or where nothing prompts for it.
func TestHandleAdviseHonoursCallShape(t *testing.T) {
	cases := []struct {
		name       string
		command    string
		background bool
		unprompted bool
		advise     bool
		skip       string
	}{
		{"plain test runner", "go test ./...", false, false, true, ""},
		{"background test runner", "go test ./...", true, false, false, ReasonBackground},
		{"unprompted test runner", "go test ./...", false, true, false, ReasonNotReadOnly},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withEnv(t, true, nil, true)
			r := Handle("kirocrew", shapedAdvice{command: c.command, background: c.background, unprompted: c.unprompted}, "")
			if (r.Advise != "") != c.advise || r.Skip != c.skip {
				t.Fatalf("advise = %q skip = %q, want advise=%v skip=%q", r.Advise, r.Skip, c.advise, c.skip)
			}
		})
	}
}

// Run alone, a reviewed command is not wrapped either, so its skip names no
// family: the report would advise to run it apart from the pipe or redirect.
func TestReviewedMetacharNamesNoFamily(t *testing.T) {
	plain := rewritingHarness(t, false, false)
	withEnv(t, true, nil, true)
	for reviewed, family := range map[bool]string{false: "go-test", true: ""} {
		r := Handle(plain, shapedShell{fakeShell: fakeShell{command: "go test ./... > out.txt"}, reviewed: reviewed}, "")
		if r.Skip != execwrap.SkipMetachar || r.SkipFamily != family || r.SkipMetachar == "" {
			t.Errorf("reviewed %v: result = %+v, want family %q", reviewed, r, family)
		}
	}
}
