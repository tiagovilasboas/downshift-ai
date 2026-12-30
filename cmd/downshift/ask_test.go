// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

// fakeAskCLI puts a CLI on PATH that records its arguments and prompt, and
// clears every variable that would name the harness running this test.
func fakeAskCLI(t *testing.T, name, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell shims")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nd=$(dirname \"$0\")\nprintf '%s\\n' \"$@\" > \"$d/args\"\ncat > \"$d/stdin\"\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	clearAskEnv(t)
	return dir
}

func clearAskEnv(t *testing.T) {
	t.Helper()
	t.Setenv(workers.WorkerMarkerEnv, "")
	for _, n := range core.AllHarnessCaps() {
		for _, env := range n.Caps.ConversationEnvs() {
			t.Setenv(env, "")
		}
	}
}

func askFile(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAskUsesTheSmallModelOfEachHarness(t *testing.T) {
	cat := catalog.Load()
	for harness, cli := range map[string]struct{ name, body string }{
		"claude-code": {"claude", `echo '{"type":"result","subtype":"success","is_error":false,"result":"- Load a.go:1","usage":{"input_tokens":70,"output_tokens":9}}'`},
		"codex":       {"codex", `while [ $# -gt 0 ]; do [ "$1" = "-o" ] && echo "- Load a.go:1" > "$2"; shift; done`},
	} {
		t.Run(harness, func(t *testing.T) {
			dir := fakeAskCLI(t, cli.name, cli.body)
			file := askFile(t, "a.go", "func Load() {}\nfunc Save() {}\n")
			var out, errOut bytes.Buffer
			// The file comes first: flags are accepted on either side.
			if code := runAsk([]string{file, "--question", "what loads?", "--harness", harness}, &out, &errOut, cat); code != 0 {
				t.Fatalf("exit %d: %s", code, errOut.String())
			}
			if out.String() != "- Load a.go:1\n" {
				t.Errorf("stdout = %q", out.String())
			}
			small := cat.ModelFor(harness, core.TierSmall).ID
			args, _ := os.ReadFile(filepath.Join(dir, "args"))
			if small == "" || !strings.Contains(string(args), small) {
				t.Errorf("args lack the small model %q: %s", small, args)
			}
			prompt, _ := os.ReadFile(filepath.Join(dir, "stdin"))
			for _, want := range []string{"2\tfunc Save() {}", "Question: what loads?"} {
				if !strings.Contains(string(prompt), want) {
					t.Errorf("prompt lacks %q", want)
				}
			}
		})
	}
}

func TestAskSaysWhatTheCallSpent(t *testing.T) {
	fakeAskCLI(t, "claude", `echo '{"type":"result","subtype":"success","is_error":false,"result":"ok","usage":{"input_tokens":70,"cache_read_input_tokens":30,"output_tokens":9}}'`)
	var out, errOut bytes.Buffer
	if code := runAsk([]string{"--harness", "claude-code", "--question", "q", askFile(t, "a.txt", "hello\n")}, &out, &errOut, catalog.Load()); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "read 6 bytes") || !strings.Contains(errOut.String(), "spent 100 input and 9 output tokens") {
		t.Errorf("stderr = %q", errOut.String())
	}
}

func TestAskFailsWithoutAnAnswer(t *testing.T) {
	fakeAskCLI(t, "claude", `echo limit >&2; exit 1`)
	var out, errOut bytes.Buffer
	code := runAsk([]string{"--harness", "claude-code", "--question", "q", askFile(t, "a.txt", "x")}, &out, &errOut, catalog.Load())
	if code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "limit") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
}

func TestAskRefusesBeforeSpending(t *testing.T) {
	ok := askFile(t, "a.txt", "x")
	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"no question":   {[]string{ok}, "--question is required"},
		"no file":       {[]string{"--question", "q"}, "at least one file"},
		"missing file":  {[]string{"--question", "q", ok, ok + ".gone"}, "not a readable file"},
		"directory":     {[]string{"--question", "q", t.TempDir()}, "not a readable file"},
		"binary":        {[]string{"--question", "q", askFile(t, "b", "a\x00b")}, "not a text file"},
		"secrets":       {[]string{"--question", "q", askFile(t, ".env.local", "A=1")}, "secrets file"},
		"private key":   {[]string{"--question", "q", askFile(t, "server.key", "A=1")}, "secrets file"},
		"too large":     {[]string{"--question", "q", askFile(t, "big", strings.Repeat("a", askMaxBytes+1))}, "limit"},
		"many too much": {[]string{"--question", "q", askFile(t, "c", strings.Repeat("a", askMaxBytes/2)), askFile(t, "d", strings.Repeat("a", askMaxBytes/2))}, "fewer at a time"},
		"no recipe":     {[]string{"--question", "q", "--harness", "cursor", ok}, "no command for a single model call"},
		"unknown flag":  {[]string{"--question", "q", "--nope", ok}, "nope"},
	} {
		t.Run(name, func(t *testing.T) {
			clearAskEnv(t)
			t.Setenv("PATH", t.TempDir())
			args := tc.args
			if name != "no recipe" {
				args = append([]string{"--harness", "claude-code"}, args...)
			}
			var out, errOut bytes.Buffer
			if code := runAsk(args, &out, &errOut, catalog.Load()); code != 2 || !strings.Contains(errOut.String(), tc.want) {
				t.Errorf("exit %d, stderr %q, want 2 and %q", code, errOut.String(), tc.want)
			}
		})
	}
}

func TestAskFindsItsHarness(t *testing.T) {
	clearAskEnv(t)
	if _, _, err := askAgent(""); err == nil || !strings.Contains(err.Error(), "--harness claude-code") {
		t.Errorf("outside a harness: err = %v", err)
	}
	caps, _ := core.CapsFor("codex")
	t.Setenv(caps.ConversationEnvs()[0], "session-1")
	if h, agent, err := askAgent(""); err != nil || h != "codex" || agent != "codex" {
		t.Errorf("inside Codex: %q %q %v", h, agent, err)
	}
	t.Setenv(workers.WorkerMarkerEnv, "1")
	var out, errOut bytes.Buffer
	if code := runAsk([]string{"--question", "q", askFile(t, "a", "x")}, &out, &errOut, catalog.Load()); code != 2 {
		t.Errorf("a worker started an ask: exit %d", code)
	}
}

func TestSecretFileAllowsTemplates(t *testing.T) {
	for name, want := range map[string]bool{".env": true, ".env.example": false, "environment.go": false, "id_rsa": true, "keys.go": false} {
		if got := secretFile(name); got != want {
			t.Errorf("secretFile(%q) = %v, want %v", name, got, want)
		}
	}
}
