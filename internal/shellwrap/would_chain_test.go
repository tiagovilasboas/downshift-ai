// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package shellwrap

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// chainEvent is a shell call whose deny/ask rule matches one exact text, so a
// rule can name a single segment of a chain.
type chainEvent struct {
	command    string
	deny       string
	background bool
	unprompted bool
}

func (c chainEvent) ShellCommand() (string, bool)       { return c.command, true }
func (c chainEvent) ShellBlocked(s string) bool         { return c.deny != "" && s == c.deny }
func (c chainEvent) ShellRewrite(s string) (any, error) { return s, nil }
func (c chainEvent) ShellRunsInBackground() bool        { return c.background }
func (c chainEvent) ShellPromptsSuppressed() bool       { return c.unprompted }

// An `&&` chain the pre-run hook wraps must read as pre-wrapped to the post-run
// hook (WouldRewriteEvent true), so its output is not compacted or logged a
// second time; every chain the pre-run hook leaves as written must read false,
// so the post-run hook still handles it.
func TestWouldRewriteEventAgreesWithHandleOnChains(t *testing.T) {
	plain := rewritingHarness(t, false, false) // claude-code
	w := "'" + testExe + "' compact -- "
	cases := []struct {
		name string
		ev   chainEvent
		env  map[string]string
		want string // wrapped command before the session/harness flags; "" = left as written
	}{
		{"cd then test", chainEvent{command: "cd x && go test ./..."}, nil, "cd x && " + w + "go test ./..."},
		{"build then test", chainEvent{command: "go build ./... && go test ./..."}, nil, w + "go build ./... && " + w + "go test ./..."},
		{"add then commit", chainEvent{command: "git add -A && git commit -m 'fix x'"}, nil,
			w + "git add -A && " + w + "'git' 'commit' '-m' 'fix x'"},
		{"&& inside double quotes", chainEvent{command: `go vet ./... && go test -run "A && B"`}, nil,
			w + "go vet ./... && " + w + `'go' 'test' '-run' 'A && B'`},
		{"pipe in a segment", chainEvent{command: "cd x && go test ./... | tee out"}, nil, ""},
		{"or list", chainEvent{command: "cd x && go test ./... || echo fail"}, nil, ""},
		{"redirect", chainEvent{command: "cd x && go test ./... > out.txt"}, nil, ""},
		{"substitution", chainEvent{command: "cd $(pwd) && go test ./..."}, nil, ""},
		{"newline", chainEvent{command: "cd x &&\ngo test ./..."}, nil, ""},
		{"unclosed quote", chainEvent{command: `go vet ./... && go test -run "A && B`}, nil, ""},
		{"nothing allowlisted", chainEvent{command: "vim a && vim b"}, nil, ""},
		{"deny rule on the kept segment", chainEvent{command: "cd x && go test ./...", deny: "cd x"}, nil, ""},
		{"deny rule on a wrapped segment", chainEvent{command: "go build ./... && go test ./...", deny: "go test ./..."}, nil, ""},
		{"background", chainEvent{command: "cd x && go test ./...", background: true}, nil, ""},
		{"prompts suppressed, not read-only", chainEvent{command: "cd x && go test ./...", unprompted: true}, nil, ""},
		{"exec off", chainEvent{command: "cd x && go test ./..."}, map[string]string{execwrap.KillSwitchEnv: "0"}, ""},
		{"nested run", chainEvent{command: "cd x && go test ./..."}, map[string]string{execwrap.DepthEnv: "1"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withEnv(t, true, tc.env, true)
			r := Handle(plain, tc.ev, "")
			got := WouldRewriteEvent(plain, tc.ev)
			if got != (r.Rewrite != nil) {
				t.Fatalf("WouldRewriteEvent = %v, Handle rewrite = %v (skip %q)", got, r.Rewrite != nil, r.Skip)
			}
			if tc.want == "" {
				if r.Rewrite != nil {
					t.Fatalf("Handle rewrote %q to %v, want it left as written", tc.ev.command, r.Rewrite)
				}
				return
			}
			if r.Rewrite == nil || r.Decision.Command != tc.want {
				t.Fatalf("Handle = %+v (skip %q), want command %q", r.Decision, r.Skip, tc.want)
			}
			// The command-only fallback (no parsed event) agrees too.
			if !WouldRewrite(plain, tc.ev.command) {
				t.Fatalf("WouldRewrite(%q) = false for a wrapped chain", tc.ev.command)
			}
		})
	}
}
