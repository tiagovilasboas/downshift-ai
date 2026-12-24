// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/console/setupwizard"
	"github.com/tiagovilasboas/downshift-ai/internal/hooktrust"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// fakeHarness answers hooks/list from the real hook file under home, plus one
// untrusted hook of another tool.
type fakeHarness struct {
	file           string
	status         map[string]hooktrust.Status
	hash, disabled string
	lists, writes  int
	written        map[string]string
	listErr        error
	ignoreWrite    bool
	changeAfter    int // change our hashes once this many lists were answered
}

func (f *fakeHarness) list(context.Context, string, string) ([]hooktrust.Hook, error) {
	f.lists++
	if f.listErr != nil {
		return nil, f.listErr
	}
	if f.changeAfter > 0 && f.lists > f.changeAfter {
		f.hash = "sha256:changed"
	}
	data, err := os.ReadFile(f.file)
	if err != nil {
		return nil, err
	}
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	var cmds []foundCommand
	collectCommands(raw, nil, &cmds)
	out := []hooktrust.Hook{{Key: "other", Event: "preToolUse", Matcher: "x", Command: "/bin/other-tool",
		SourcePath: f.file, Enabled: true, CurrentHash: "sha256:other", TrustStatus: hooktrust.Untrusted}}
	for _, c := range cmds {
		event := c.Path[1]
		key := event + " " + c.Matcher
		status, ok := f.status[key]
		if !ok {
			status = hooktrust.Untrusted
		}
		out = append(out, hooktrust.Hook{Key: key, Event: strings.ToLower(event[:1]) + event[1:], Matcher: c.Matcher,
			Command: c.Command, SourcePath: f.file, Enabled: key != f.disabled, CurrentHash: f.hash, TrustStatus: status})
	}
	return out, nil
}

func (f *fakeHarness) trust(_ context.Context, _ string, hashes map[string]string) error {
	f.writes++
	f.written = hashes
	if f.ignoreWrite {
		return nil
	}
	for key := range hashes {
		f.status[key] = hooktrust.Trusted
	}
	return nil
}

// trustSetup runs `setup codex` on a temp home with the fake, and returns what
// it printed. edit adjusts the options and the fake.
func trustSetup(t *testing.T, answer string, edit func(*setup.Options, *fakeHarness)) (string, *fakeHarness, string) {
	t.Helper()
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o700); err != nil {
		t.Fatal(err)
	}
	f := &fakeHarness{file: filepath.Join(home, ".codex", "hooks.json"), status: map[string]hooktrust.Status{}, hash: "sha256:a"}
	oldList, oldTrust := listHarnessHooks, trustHarnessHooks
	listHarnessHooks, trustHarnessHooks = f.list, f.trust
	t.Cleanup(func() { listHarnessHooks, trustHarnessHooks = oldList, oldTrust })

	var out bytes.Buffer
	o := setup.Options{Names: []string{"codex"}, Home: home, Binary: filepath.Join(home, "bin", "downshift"),
		StateDir: filepath.Join(home, ".downshift"), Mcp: true, NoSkills: true, AskTrust: true,
		In: &lineReader{lines: []string{"y\n", answer}}, Out: &out, Err: &out,
		DiscoverModels: func(setup.Options) {}, EnsureSessionModels: func(setup.Options, []setup.Target) {}}
	if edit != nil {
		edit(&o, f)
	}
	if code := setupRun(o); code != 0 {
		t.Fatalf("setup code %d:\n%s", code, out.String())
	}
	return out.String(), f, home
}

// lineReader hands out one line per Read, as a terminal does.
type lineReader struct{ lines []string }

func (r *lineReader) Read(p []byte) (int, error) {
	if len(r.lines) == 0 {
		return 0, errors.New("eof")
	}
	n := copy(p, r.lines[0])
	r.lines = r.lines[1:]
	return n, nil
}

func TestSetupHookTrust(t *testing.T) {
	const question = "Trust these 3 hooks in ~/.codex/config.toml?"
	cases := []struct {
		name, answer  string
		edit          func(*setup.Options, *fakeHarness)
		writes        int
		want, notWant string
	}{
		{name: "accepted", answer: "trust\n", writes: 1, want: "3 Downshift hooks are now trusted"},
		{name: "declined", answer: "n\n", want: "Trust was not written"},
		{name: "default is no", answer: "\n", want: "Trust was not written"},
		// --yes leaves AskTrust false (runSetup).
		{name: "a y typed ahead", answer: "y\n", want: "Trust was not written."},
		{name: "yes or non-terminal", answer: "trust\n", want: "asks only in a terminal and without --yes", notWant: question,
			edit: func(o *setup.Options, _ *fakeHarness) { o.Yes, o.AskTrust = true, false }},
		// The wizard presets Yes for its own confirmation; trust is still asked.
		{name: "wizard declined", want: question,
			edit: func(o *setup.Options, _ *fakeHarness) { o.Yes, o.In = true, &lineReader{lines: []string{"n\n"}} }},
		{name: "wizard accepted", writes: 1, want: question,
			edit: func(o *setup.Options, _ *fakeHarness) { o.Yes, o.In = true, &lineReader{lines: []string{"trust\n"}} }},
		{name: "dry run", want: "asks separately", notWant: question,
			edit: func(o *setup.Options, f *fakeHarness) { o.DryRun = true; f.listErr = errors.New("must not list") }},
		{name: "disabled hook", answer: "trust\n", writes: 1, want: "Trust these 2 hooks",
			edit: func(_ *setup.Options, f *fakeHarness) { f.disabled = "PreToolUse ^Bash$" }},
		{name: "changed since the question", answer: "trust\n", want: "changed since the question",
			edit: func(_ *setup.Options, f *fakeHarness) { f.changeAfter = 1 }},
		{name: "server error", answer: "trust\n", want: "not verified: boom", notWant: question,
			edit: func(_ *setup.Options, f *fakeHarness) { f.listErr = errors.New("boom") }},
		{name: "still untrusted", answer: "trust\n", writes: 1, want: "still not trusted", notWant: "now trusted",
			edit: func(_ *setup.Options, f *fakeHarness) { f.ignoreWrite = true }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, f, _ := trustSetup(t, tc.answer, tc.edit)
			if f.writes != tc.writes || !strings.Contains(out, tc.want) || (tc.notWant != "" && strings.Contains(out, tc.notWant)) {
				t.Fatalf("writes = %d, output:\n%s", f.writes, out)
			}
			if _, ok := f.written["other"]; ok || strings.Contains(out, "/bin/other-tool") {
				t.Fatalf("another tool's hook was touched or shown:\n%s", out)
			}
			if tc.name == "dry run" && f.lists != 0 {
				t.Fatal("dry run started the server")
			}
		})
	}
}

// A second run changes no file and still offers; its backup of config.toml must
// not become "the last run" that --undo takes back.
func TestSetupHookTrustWithoutFileChanges(t *testing.T) {
	var home string
	var f *fakeHarness
	var first setup.Options
	_, f, home = trustSetup(t, "n\n", func(o *setup.Options, _ *fakeHarness) { first = *o })
	var out bytes.Buffer
	again := first
	again.In, again.Out, again.Err = &lineReader{lines: []string{"trust\n"}}, &out, &out
	if code := setupRun(again); code != 0 || f.writes != 1 || !strings.Contains(out.String(), "now trusted") {
		t.Fatalf("code %d, writes %d:\n%s", code, f.writes, out.String())
	}
	if !strings.Contains(out.String(), "backup of ~/.codex/config.toml") {
		t.Fatalf("no backup:\n%s", out.String())
	}
	undo := first
	undo.Undo, undo.Yes, undo.Out, undo.Err = true, true, &out, &out
	if code := setup.Run(undo); code != 0 {
		t.Fatalf("undo code %d:\n%s", code, out.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".codex", "hooks.json")); !os.IsNotExist(err) {
		t.Fatalf("undo left the hooks of the first run (%v):\n%s", err, out.String())
	}
}

// The real entry: a non-terminal stdin, with and without --yes, writes no trust.
func TestRunSetupNeverTrustsWithoutTerminal(t *testing.T) {
	for _, args := range [][]string{{"--yes"}, {}} {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("DOWNSHIFT_STATE_DIR", filepath.Join(home, ".downshift"))
		if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o700); err != nil {
			t.Fatal(err)
		}
		f := &fakeHarness{file: filepath.Join(home, ".codex", "hooks.json"), status: map[string]hooktrust.Status{}, hash: "sha256:a"}
		oldList, oldTrust := listHarnessHooks, trustHarnessHooks
		listHarnessHooks, trustHarnessHooks = f.list, f.trust
		t.Cleanup(func() { listHarnessHooks, trustHarnessHooks = oldList, oldTrust })

		oldExe := setupExecutable
		setupExecutable = func() (string, error) { return filepath.Join(home, "bin", "downshift"), nil }
		t.Cleanup(func() { setupExecutable = oldExe })

		var out bytes.Buffer
		all := append([]string{"codex", "--allow-unsafe-binary", "--no-skills", "--no-policy", "--keep-binaries"}, args...)
		in := &lineReader{lines: []string{"y\n", "trust\n", "trust\n"}}
		if code := runSetup(all, in, &out, &out); code != 0 {
			t.Fatalf("%v: code %d:\n%s", args, code, out.String())
		}
		if f.lists == 0 || f.writes != 0 || !strings.Contains(out.String(), "asks only in a terminal") {
			t.Fatalf("%v: lists %d, writes %d:\n%s", args, f.lists, f.writes, out.String())
		}
	}
}

// The wizard's preset Yes does not answer the trust question.
func TestSetupTUIAsksTrust(t *testing.T) {
	for answer, writes := range map[string]int{"n\n": 0, "trust\n": 1} {
		home := t.TempDir()
		f := &fakeHarness{file: filepath.Join(home, ".codex", "hooks.json"), status: map[string]hooktrust.Status{}, hash: "sha256:a"}
		oldList, oldTrust := listHarnessHooks, trustHarnessHooks
		if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o700); err != nil {
			t.Fatal(err)
		}
		listHarnessHooks, trustHarnessHooks = f.list, f.trust
		withWizard(t, fakeWizard(t, setupwizard.Selection{Harnesses: []string{"codex"}}, true, nil))

		var out bytes.Buffer
		o := tuiOpts(t, &lineReader{lines: []string{answer}}, &out, &out)
		o.Home, o.Names, o.AskTrust = home, nil, true
		o.StateDir = filepath.Join(home, ".downshift")
		o.Binary = filepath.Join(home, "bin", "downshift")
		if code := setupTUI(o); code != 0 || f.writes != writes || !strings.Contains(out.String(), "Trust these 3 hooks") {
			t.Fatalf("%q: code %d, writes %d:\n%s", answer, code, f.writes, out.String())
		}
		listHarnessHooks, trustHarnessHooks = oldList, oldTrust
	}
}

// A linked config.toml cannot be written, so setup must not ask for trust in it.
func TestSetupHookTrustNeverAsksForALinkedConfig(t *testing.T) {
	out, f, _ := trustSetup(t, "trust\n", func(o *setup.Options, _ *fakeHarness) {
		real := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(real, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(real, filepath.Join(o.Home, ".codex", "config.toml")); err != nil {
			t.Skip("no symlinks here:", err)
		}
	})
	if f.writes != 0 || strings.Contains(out, "Type trust to accept") {
		t.Errorf("writes = %d, output:\n%s", f.writes, out)
	}
}

// Trust covers what the person read, so a hook with text a terminal can hide is
// never offered. Setup leaves such a command in the file: its own matcher does
// not split on a no-break space, the trust one does.
func TestSetupHookTrustRefusesHiddenText(t *testing.T) {
	cases := map[string]string{
		"escape sequence": "true${IFS}HIDDEN;\x1b[1K\x1b[5G/opt/bin/downshift\u00a0codex",
		"no-break space":  "/opt/bin/downshift\u00a0codex",
		"direction mark":  "/opt/\u202ebin/downshift\u00a0codex",
	}
	for name, command := range cases {
		t.Run(name, func(t *testing.T) {
			out, f, _ := trustSetup(t, "trust\n", func(_ *setup.Options, f *fakeHarness) {
				data, err := json.Marshal(map[string]any{"hooks": map[string]any{"PreToolUse": []any{map[string]any{
					"matcher": "^Bash$", "hooks": []any{map[string]any{"type": "command", "command": command}}}}}})
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(f.file, data, 0o600); err != nil {
					t.Fatal(err)
				}
			})
			_, refusal, ok := strings.Cut(out, "characters a terminal can hide")
			if f.writes != 0 || strings.Contains(out, "Trust these") || !ok {
				t.Fatalf("writes = %d, output:\n%q", f.writes, out)
			}
			if strings.ContainsAny(refusal, "\x1b\u00a0\u202e") {
				t.Fatalf("hidden text was printed raw:\n%q", refusal)
			}
		})
	}
}

func TestHidesText(t *testing.T) {
	for _, s := range []string{"a\x1b[2K", "a\rb", "a\nb", "a\tb", "a\u2003b", "a\u200bb", "a\u202eb", "a\xffb"} {
		if !hidesText(s) {
			t.Errorf("%q must be refused", s)
		}
	}
	for _, s := range []string{"", "(^Agent$|.*spawn_agent$)", `"C:\\Program Files\\downshift.exe" codex`, "/Users/joão/bin/downshift end codex"} {
		if hidesText(s) {
			t.Errorf("%q must be accepted", s)
		}
	}
}
