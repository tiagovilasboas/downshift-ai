// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/session"
)

// A reply of a Claude Code newer than the embedded catalog: 9.9 has no row.
const claudeInitReply = `{"type":"system","subtype":"other"}
{"type":"control_response","response":{"subtype":"success","request_id":"models","response":{"models":[
{"value":"default","resolvedModel":"claude-opus-9-9"},
{"value":"opus","resolvedModel":"claude-opus-9-9[1m]","supportedEffortLevels":["low","high"]},
{"value":"opus[1m]","resolvedModel":"claude-opus-9-9[1m]"},
{"value":"fable","resolvedModel":"claude-fable-9-9"},
{"value":"sonnet","resolvedModel":"claude-sonnet-9-9"},
{"value":"haiku","resolvedModel":"claude-haiku-9-9"},
{"value":"novel","resolvedModel":"claude-novel-1"},
{"value":"claude-opus-4-8","resolvedModel":"claude-opus-4-8"}]}}}`

func claudeReply(s string) []byte {
	head, tail, _ := strings.Cut(s, "\n")
	return []byte(head + "\n" + strings.ReplaceAll(tail, "\n", ""))
}

func TestClaudeCLIModelsNewerThanTheCatalogAreRanked(t *testing.T) {
	models, err := parseClaudeInit(claudeReply(claudeInitReply))
	if err != nil {
		t.Fatal(err)
	}
	r := Order("claude-code", models, catalog.Load())
	if want := []string{"claude-haiku-9-9", "claude-sonnet-9-9", "claude-fable-9-9", "claude-opus-9-9"}; !reflect.DeepEqual(r.IDs, want) {
		t.Fatalf("ordered = %v, want %v", r.IDs, want)
	}
	if !reflect.DeepEqual(r.Unranked, []string{"claude-novel-1"}) {
		t.Fatalf("a model of no known family must stay unranked, got %v", r.Unranked)
	}
	if r.Metadata[0].Native != "opus" {
		t.Fatalf("the name a spawn takes was lost: %+v", r.Metadata[0])
	}
	if !reflect.DeepEqual(models[0].Efforts, []string{"low", "high"}) {
		t.Fatalf("efforts = %v", models[0].Efforts)
	}
}

func TestClaudeCLIReplyWithoutModelsIsAnError(t *testing.T) {
	for _, in := range []string{"", "not json", `{"type":"control_response","response":{"response":{"models":[]}}}`} {
		if got, err := parseClaudeInit([]byte(in)); err == nil {
			t.Errorf("%q gave %v, want an error", in, got)
		}
	}
}

func TestClaudeBinPrefersTheOneRunningTheSession(t *testing.T) {
	prev := trustedBinaryFn
	trustedBinaryFn = func(string) bool { return true }
	t.Cleanup(func() { trustedBinaryFn = prev })
	session := filepath.Join(t.TempDir(), "claude")
	versioned := filepath.Join(t.TempDir(), "claude", "versions", "9.9.9")
	emptyPathHome(t)
	exe := func(path string) func(string) string { return func(string) string { return path } }
	for _, tc := range []struct {
		name string
		env  map[string]string
		exe  string
		want string
	}{
		{"exec path", map[string]string{"CLAUDE_CODE_EXECPATH": session}, "", session},
		{"process of the session", map[string]string{"CLAUDE_PID": "42"}, session, session},
		{"pid of another program", map[string]string{"CLAUDE_PID": "42"}, filepath.Join(t.TempDir(), "node"), ""},
		{"native installer", map[string]string{"CLAUDE_PID": "42"}, versioned, versioned},
		{"relative path is not trusted", map[string]string{"CLAUDE_CODE_EXECPATH": "claude"}, "", ""},
		{"deleted linux binary", map[string]string{"CLAUDE_PID": "42"}, session + " (deleted)", ""},
		{"deleted native installer binary", map[string]string{"CLAUDE_PID": "42"}, versioned + " (deleted)", ""},
		{"outside a session", nil, session, ""},
	} {
		got, ok := claudeBin(func(k string) string { return tc.env[k] }, exe(tc.exe))
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestClaudeBinRejectsUntrustedPathsAndSymlinks(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	realBin := filepath.Join(dir, "claude")
	if err := os.WriteFile(realBin, []byte("x"), 0o700); err != nil {
		t.Fatal(err)
	}
	linkDir := t.TempDir()
	linkBin := filepath.Join(linkDir, "claude")
	if err := os.Symlink(realBin, linkBin); err != nil && runtime.GOOS != "windows" {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		env  map[string]string
		exe  string
	}{
		{"untrusted execpath", map[string]string{"CLAUDE_CODE_EXECPATH": realBin}, ""},
		{"untrusted pid exe", map[string]string{"CLAUDE_PID": "42"}, realBin},
		{"untrusted symlink execpath", map[string]string{"CLAUDE_CODE_EXECPATH": linkBin}, ""},
	} {
		if got, ok := claudeBin(func(k string) string { return tc.env[k] }, func(string) string { return tc.exe }); ok {
			t.Errorf("%s: got %q, want rejected", tc.name, got)
		}
	}
}

func TestClaudeCLIEnvKeepsTheEntrypointAndNoSecret(t *testing.T) {
	for _, bin := range []string{filepath.Join(t.TempDir(), "claude"), filepath.Join(t.TempDir(), "claude", "versions", "9.9.9")} {
		got := cliEnvForOS([]string{"CLAUDE_CODE_ENTRYPOINT=claude-desktop", "CLAUDE_CONFIG_DIR=/c", "CLAUDE_CODE_MESSAGING_TOKEN=x", "ANTHROPIC_API_KEY=x"}, bin, "linux")
		if want := []string{"CLAUDE_CODE_ENTRYPOINT=claude-desktop", "CLAUDE_CONFIG_DIR=/c"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("env = %v, want %v", got, want)
		}
	}
}

func TestDefaultsAskClaudeCodeItselfLast(t *testing.T) {
	var names []string
	for _, s := range Defaults() {
		if s.Harness() == "claude-code" {
			names = append(names, s.Name())
		}
	}
	// A later outcome replaces an earlier one for the same harness.
	if len(names) == 0 || names[len(names)-1] != (ClaudeCLI{}).Name() {
		t.Fatalf("claude-code sources = %v, want the CLI last", names)
	}
}

func TestTriggerWhenTheListIsOutdated(t *testing.T) {
	now := time.Now()
	entry := func(source string, ids ...string) Entry {
		e := Entry{Source: source, FetchedAt: now.Add(-2 * time.Hour)}
		for _, id := range ids {
			e.Models = append(e.Models, Model{ID: id})
		}
		return e
	}
	for _, tc := range []struct {
		name, harness, model string
		entry                Entry
		want                 bool
	}{
		{"session runs a newer model", "claude-code", "claude-opus-9-9", entry("cli", "claude-opus-9-8"), true},
		{"same rule on another harness", "codex", "gpt-9.2-sol", entry("cache", "gpt-9.1-sol"), true},
		{"context suffix is not a version", "claude-code", "claude-opus-9-8[1m]", entry("cli", "claude-opus-9-8"), false},
		{"release date is not a version", "claude-code", "claude-opus-9-8-20990101", entry("cli", "claude-opus-9-8"), false},
		{"listed", "codex", "gpt-9.1-sol", entry("cache", "gpt-9.1-sol", "gpt-9.0-sol"), false},
		{"older than the list", "claude-code", "claude-opus-9-7", entry("cli", "claude-opus-9-8"), false},
		{"unknown line", "codex", "custom-1", entry("cache", "gpt-9.1-sol"), false},
		{"no session model", "codex", "", entry("cache", "gpt-9.1-sol"), false},
		{"a reported hint is not a detection", "codex", "", entry(session.SourceMCP, "gpt-9.1-sol"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "discovered.json")
			if err := Merge(path, map[string]Entry{tc.harness: tc.entry}); err != nil {
				t.Fatal(err)
			}
			r := Refresher{CachePath: path, Sources: Defaults(), TTL: 24 * time.Hour, Spawn: func(string) error { return nil }}
			got, err := r.TriggerFor(tc.harness, tc.model)
			if err != nil || got != tc.want {
				t.Fatalf("triggered = %v (%v), want %v", got, err, tc.want)
			}
		})
	}
}

func TestClaudeCLIFailureIsReported(t *testing.T) {
	old := claudeRun
	t.Cleanup(func() { claudeRun = old })
	var args []string
	claudeRun = func(_ context.Context, _, _ string, a ...string) ([]byte, error) {
		args = a
		return nil, errors.New("boom")
	}
	if _, err := (ClaudeCLI{Bin: "claude"}).Discover(context.Background()); err == nil {
		t.Fatal("want an error")
	}
	if !slices.Contains(args, "--no-session-persistence") || !slices.Contains(args, "--setting-sources") {
		t.Fatalf("the listing must load no user hooks and leave no session: %v", args)
	}
}

func TestAListJustFetchedIsNotAskedAgainForANewerModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "discovered.json")
	e := Entry{Source: "cli", FetchedAt: time.Now(), Models: []Model{{ID: "claude-opus-9-8"}}}
	if err := Merge(path, map[string]Entry{"claude-code": e}); err != nil {
		t.Fatal(err)
	}
	r := Refresher{CachePath: path, Sources: Defaults(), TTL: 24 * time.Hour, Spawn: func(string) error { return nil }}
	if got, err := r.TriggerFor("claude-code", "claude-opus-9-9"); got || err != nil {
		t.Fatalf("triggered = %v (%v), want no round", got, err)
	}
}

func TestAClaudePlantedInTheRepositoryIsNotRun(t *testing.T) {
	dir := t.TempDir() // a temp directory is as untrusted as the working one
	name := "claude"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("PATH", dir)
	if p, ok := claudeBin(func(string) string { return "" }, processExe); ok {
		t.Fatalf("%s would run", p)
	}
}

func TestAModelWithAnUnsafeNativeNameIsDropped(t *testing.T) {
	got := validModels([]Model{{ID: "a-1", Native: "x\x1b]0;y\a"}, {ID: "b-1", Native: "b"}, {ID: "c-1@20990101"}})
	if len(got) != 2 || got[0].ID != "b-1" || got[1].ID != "c-1@20990101" {
		t.Fatalf("got %+v", got)
	}
}
