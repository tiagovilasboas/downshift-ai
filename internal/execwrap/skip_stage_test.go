// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSkipRefusedStage(t *testing.T) {
	cases := []struct {
		name, cmd, want string
	}{
		{"wrapped", "go test ./...", ""},
		{"wrapped chain", "echo hi && go test ./...", ""},
		{"plain unknown program", "vim a", StageNotAllowlisted},
		{"quoted unknown program", `echo "x"`, StageNotAllowlisted},
		{"compound around unknown program", "vim a | tail -5", StageNotAllowlisted},
		{"chain of unknown programs", "vim a && vim b", StageNotAllowlisted},
		{"quoted unknown program in a pipe", "grep -n 'X' f.go | head -5", StageNotAllowlisted},
		{"chain of quoted unknown programs", "echo 'a b' && echo 'c d'", StageNotAllowlisted},
		{"heredoc", "cat <<EOF\nx\nEOF", StageHeredoc},
		{"heredoc before substitution", "cat <<EOF\n$(id)\nEOF", StageHeredoc},
		{"for loop", "for f in a b; do go test ./$f; done", StageLoop},
		{"while loop on lines", "while read l\ndo echo x\ndone", StageLoop},
		{"if", "if [ -f go.mod ]; then go test ./...; fi", StageLoop},
		{"command substitution", "go test $(go list ./...)", StageSubstitution},
		{"backtick", "go test `go list ./...`", StageSubstitution},
		{"substitution in double quotes", `go test -run "$(cat f)" ./...`, StageSubstitution},
		{"process substitution", "git diff <(sort a) b", StageSubstitution},
		{"newline", "go test ./a\ngo test ./b", StageNewline},
		{"newline in a quote", "git commit -m 'a\nb'", StageNewline},
		{"redirect to a file", "go test ./... > out.txt", StageRedirect},
		{"append", "go test ./... >> out.txt", StageRedirect},
		{"input", "go test ./... < in.txt", StageRedirect},
		{"both streams to a file", "go test ./... &> out.txt", StageRedirect},
		{"redirect before variable", "go test ./... > $OUT", StageRedirect},
		{"variable", "go test $PKG", StageVariable},
		{"braced variable", "go test ${PKG}", StageVariable},
		{"variable in double quotes", `go test -run "$T" ./...`, StageVariable},
		{"background", "go test ./... &", StageBackground},
		{"or list", "go test ./... || echo failed", StageOrList},
		{"glob", "git add *.go", StageGlob},
		{"brace", "git add a.{go,md}", StageGlob},
		{"cd with a tilde", "cd ~/p && cat F", StageCdForm},
		{"cd with a quoted directory", `cd "/p q" && cat F`, StageCdForm},
		{"cd form before pipe stages", "cd ~/p && git log | grep a | sort | head", StageCdForm},
		{"four pipe stages", "git log --oneline | grep fix | sort | uniq | head -5", StagePipeStages},
		{"unsupported pipe stage", "git log | awk x", StagePipeFilter},
		{"pipe to a shell", "cat f | head | sh", StagePipeFilter},
		{"home directory outside a cd", "cat ~/notes.txt", StageTilde},
		{"leading tilde on a revision", "git show ~1 --stat | head", StageTilde},
		{"quoted segment kept in a chain", "echo 'a b' && go test ./...", StageQuotedKeptSegment},
		{"quoted grep kept in a chain", "cd pkg && sed -n 1,20p f.go && grep -n 'X' f.go | head -5", StageQuotedKeptSegment},
		{"leading caret on a revision", "git log ^main --stat", StageCaret},
		{"subshell", "(go test ./...)", StageMetachar},
		{"unclosed quote", "git commit -m 'x", StageMetachar},
		{"accepted stderr merge is no redirect", "(go test ./... 2>&1)", StageMetachar},
		{"accepted discard is no redirect", "(go test ./... 2>/dev/null)", StageMetachar},
		{"accepted exit-zero tail is no or list", "(go test ./...) || true", StageMetachar},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Decide(c.cmd, "/bin/downshift")
			if got := SkipRefusedStage(d, c.cmd); got != c.want {
				t.Errorf("SkipRefusedStage(%q) = %q, want %q (reason %q)", c.cmd, got, c.want, d.Reason)
			}
		})
	}
}

func TestSkipRefusedStageOnlyForPolicyRefusals(t *testing.T) {
	for _, reason := range []string{"disabled", "blocked_by_user_rules", ReasonTooLong, ReasonAlreadyWrapped, ReasonGuardedSegment} {
		if got := SkipRefusedStage(Decision{Reason: reason}, "go test $(id)"); got != "" {
			t.Errorf("SkipRefusedStage(reason %q) = %q, want none", reason, got)
		}
	}
}

func TestSkipStagesAreKnownCodes(t *testing.T) {
	known := map[string]bool{}
	for _, s := range SkipStages {
		if known[s] || s == "" || strings.ContainsAny(s, " /$") {
			t.Fatalf("stage %q is empty, repeated or not a code", s)
		}
		known[s] = true
	}
	for _, cmd := range []string{"vim a", "go test $(id)", "cd ~/p && cat F", "(go test)", "a | b | c | d"} {
		if s := SkipRefusedStage(Decide(cmd, "/bin/downshift"), cmd); !known[s] {
			t.Errorf("SkipRefusedStage(%q) = %q, not in SkipStages", cmd, s)
		}
	}
}

// The stage is added next to the reason: a row written before it existed
// still parses, and a new row holds the code and no command text.
func TestSkipStageLogAddsAFieldAndNoCommandText(t *testing.T) {
	p := filepath.Join(t.TempDir(), SkipsFileName)
	old := `{"ts":"2026-11-01T00:00:00Z","reason":"metachar","harness":"claude-code","metachar":"pipe","kind":"pipe_other"}` + "\n"
	if err := os.WriteFile(p, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := `cd "/secret dir" && cat token.txt`
	d := Decide(cmd, "/bin/downshift")
	ev := SkipEvent{Reason: SkipReason(d, cmd), Harness: "claude-code", Kind: MetacharKind(cmd), Stage: SkipRefusedStage(d, cmd)}
	if err := AppendSkipEvent(p, ev, time.Now()); err != nil {
		t.Fatal(err)
	}
	skips, err := ReadSkips(p)
	if err != nil || len(skips) != 2 {
		t.Fatalf("ReadSkips = %+v, %v; want two rows", skips, err)
	}
	if skips[0].Reason != SkipMetachar || skips[0].Kind != KindPipeOther || skips[0].Stage != "" {
		t.Errorf("old row = %+v, want it unchanged with no stage", skips[0])
	}
	if skips[1].Reason != SkipMetachar || skips[1].Stage != StageCdForm {
		t.Errorf("new row = %+v, want reason metachar and stage cd_form", skips[1])
	}
	raw, _ := os.ReadFile(p)
	if strings.Contains(string(raw), "secret") || strings.Contains(string(raw), "token") {
		t.Fatalf("skip log holds command text: %s", raw)
	}
	var row map[string]any
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if err := json.Unmarshal([]byte(lines[1]), &row); err != nil || row["stage"] != StageCdForm || row["reason"] != SkipMetachar {
		t.Fatalf("new row JSON = %s (%v), want the reason and stage fields", lines[1], err)
	}
}
