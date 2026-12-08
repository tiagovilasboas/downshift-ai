// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// claudeCodeOutputLimit is the size above which Claude Code saves a Bash
// result to a file and shows the model only a short preview, so a rewrite
// after that point saves nothing.
const claudeCodeOutputLimit = 30000

// bigHookRun is what a pre-push hook running make check prints on stderr: the
// step lines and one passing go test line per package, over the limit.
func bigHookRun() string {
	var b strings.Builder
	b.WriteString("┃  pre-push ❯ make check\n[1/2] gofmt, go vet\n[2/2] go test -count=1 ./...\n")
	for i := 0; i < 450; i++ {
		fmt.Fprintf(&b, "ok  \tgithub.com/acme/widget/internal/domain%03d/service/handlers/transport\t0.%02ds\n", i, i%100)
	}
	return b.String()
}

func fakeGitStderr(t *testing.T, text string, exit int) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "err.txt")
	if err := os.WriteFile(src, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeBin(t, "git", fmt.Sprintf("cat %s >&2; exit %d", src, exit))
}

// A push whose pre-push hook prints more than Claude Code's output limit is
// cut well below it, and git's own lines survive.
func TestRun_GitPushLargeHookOutputIsCut(t *testing.T) {
	text := bigHookRun() + "To github.com:acme/widget.git\n   1a2b3c4..5d6e7f8  feat/x -> feat/x\n"
	if len(text) <= claudeCodeOutputLimit {
		t.Fatalf("fixture is %d bytes, want over %d", len(text), claudeCodeOutputLimit)
	}
	fakeGitStderr(t, text, 0)
	r, out, errOut := run(t, []string{"git", "push", "origin", "feat/x"}, true)
	if !r.Compacted || r.ExitCode != 0 {
		t.Fatalf("compacted=%v exit=%d", r.Compacted, r.ExitCode)
	}
	if n := len(out) + len(errOut); n > claudeCodeOutputLimit/3 {
		t.Fatalf("emitted %d bytes of %d, want under %d", n, len(text), claudeCodeOutputLimit/3)
	}
	for _, want := range []string{"To github.com:acme/widget.git", "feat/x -> feat/x"} {
		if !strings.Contains(out+errOut, want) {
			t.Errorf("lost %q:\n%s", want, out)
		}
	}
}

// A failed push keeps every error, rejection, hint and hook failure line
// byte for byte, whatever the hook printed before it.
func TestRun_GitPushFailuresKeepTheirLines(t *testing.T) {
	cases := []struct {
		name  string
		tail  string
		lines []string
	}{
		{"non-fast-forward", "To github.com:acme/widget.git\n ! [rejected]        feat/x -> feat/x (non-fast-forward)\n" +
			"error: failed to push some refs to 'github.com:acme/widget.git'\n" +
			"hint: Updates were rejected because the tip of your current branch is behind\n",
			[]string{" ! [rejected]        feat/x -> feat/x (non-fast-forward)", "error: failed to push some refs to 'github.com:acme/widget.git'",
				"hint: Updates were rejected because the tip of your current branch is behind"}},
		{"hook failure", "--- FAIL: TestHandlerRejectsEmptyBody (0.00s)\n    handler_test.go:42: got 200, want 400\n" +
			"FAIL\tgithub.com/acme/widget/internal/domain007/service/handlers\t0.07s\n" +
			"make: *** [check] Error 1\nerror: failed to push some refs to 'github.com:acme/widget.git'\n",
			[]string{"    handler_test.go:42: got 200, want 400", "make: *** [check] Error 1", "error: failed to push some refs to 'github.com:acme/widget.git'"}},
		{"remote refused", "remote: error: GH006: Protected branch update failed for refs/heads/main.\n" +
			"To github.com:acme/widget.git\n ! [remote rejected] main -> main (protected branch hook declined)\n",
			[]string{"remote: error: GH006: Protected branch update failed for refs/heads/main.", " ! [remote rejected] main -> main (protected branch hook declined)"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text := bigHookRun() + tc.tail
			fakeGitStderr(t, text, 1)
			r, out, errOut := run(t, []string{"git", "push"}, true)
			if r.ExitCode != 1 {
				t.Fatalf("exit=%d, want 1", r.ExitCode)
			}
			got := out + errOut
			for _, want := range tc.lines {
				if !strings.Contains(got, want+"\n") {
					t.Errorf("lost line %q:\n%s", want, got)
				}
			}
			if len(got) >= len(text) {
				t.Errorf("emitted %d bytes of %d, nothing cut", len(got), len(text))
			}
		})
	}
}
