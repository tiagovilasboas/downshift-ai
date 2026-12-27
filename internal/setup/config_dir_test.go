// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// claudeIn answers CLAUDE_CONFIG_DIR with dir and nothing else.
func claudeIn(dir string) func(string) string {
	return func(k string) string {
		if k == "CLAUDE_CONFIG_DIR" {
			return dir
		}
		return ""
	}
}

// runIn runs setup for Claude Code with CLAUDE_CONFIG_DIR set to dir.
func (e *setupEnv) runIn(dir string, set func(*Options)) (code int, out, errOut string) {
	e.t.Helper()
	var o, er bytes.Buffer
	opts := Options{Home: e.home, Binary: testBin, SkipDiscovery: true, Yes: true, In: strings.NewReader(""),
		Out: &o, Err: &er, Names: []string{"claude-code"}, Getenv: claudeIn(dir)}
	opts.Now = func() time.Time {
		e.tick++
		return time.Date(2026, 10, 13, 12, 0, 0, e.tick*1000, time.UTC)
	}
	if set != nil {
		set(&opts)
	}
	return Run(opts), o.String(), er.String()
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range list {
		names = append(names, f.Name())
	}
	return names
}

func TestSetupFollowsTheConfigDirVariable(t *testing.T) {
	for name, outside := range map[string]bool{"inside home": false, "outside home": true} {
		t.Run(name, func(t *testing.T) {
			e := newSetupEnv(t, ".claude", ".claude-work")
			dir := e.path(".claude-work")
			if outside {
				dir = t.TempDir()
			}
			settings := filepath.Join(dir, "settings.json")
			const before = `{"model": "opus"}`
			if err := os.WriteFile(settings, []byte(before), 0o600); err != nil {
				t.Fatal(err)
			}
			code, out, errOut := e.runIn(dir, nil)
			if code != 0 {
				t.Fatalf("exit %d\n%s%s", code, out, errOut)
			}
			raw, err := os.ReadFile(settings)
			if err != nil {
				t.Fatal(err)
			}
			if got := hookCommands(t, parseDoc(t, string(raw)), "SubagentStop"); !slices.Equal(got, []string{testBin + " claude-code-subagent-stop"}) {
				t.Errorf("SubagentStop hooks = %v", got)
			}
			for _, rel := range []string{"CLAUDE.md", "skills/downshift-agents"} {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
					t.Errorf("%s was not written in the named directory: %v", rel, err)
				}
			}
			if got := dirEntries(t, e.path(".claude")); len(got) != 0 {
				t.Errorf("the default directory was written: %v", got)
			}
			if note := `set "model": "opusplan" in ` + Display(e.home, settings); !strings.Contains(out, note) {
				t.Errorf("the notes do not name the directory: want %q", note)
			}

			if code, out, errOut := e.runIn(dir, func(o *Options) { o.Undo = true }); code != 0 {
				t.Fatalf("undo exit %d\n%s%s", code, out, errOut)
			}
			if raw, _ := os.ReadFile(settings); string(raw) != before {
				t.Errorf("undo left %s", raw)
			}
		})
	}
}

func TestSetupConfigDirMissingIsNotTheDefault(t *testing.T) {
	e := newSetupEnv(t, ".claude")
	code, _, errOut := e.runIn(e.path(".claude-gone"), nil)
	if code == 0 || !strings.Contains(errOut, ".claude-gone does not exist") {
		t.Errorf("exit %d, stderr %q", code, errOut)
	}
	if got := dirEntries(t, e.path(".claude")); len(got) != 0 {
		t.Errorf("fell back to the default directory: %v", got)
	}
}

func TestSetupConfigDirUnsetKeepsTheDefault(t *testing.T) {
	e := newSetupEnv(t, ".claude", ".claude-work")
	if code, out, errOut := e.runIn("", nil); code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(e.read(".claude/settings.json"), testBin) {
		t.Error("the default directory was not wired")
	}
	if got := dirEntries(t, e.path(".claude-work")); len(got) != 0 {
		t.Errorf("another directory was written: %v", got)
	}
}

// claudeCLIIn stands in for the claude CLI, which keeps its user file inside
// the named directory: `mcp add` and `mcp remove` edit file.
func claudeCLIIn(t *testing.T, file string) Exec {
	return Exec{
		LookPath: func(string) (string, error) { return "/bin/claude", nil },
		Run: func(_ string, args ...string) ([]byte, error) {
			if args[0] != "mcp" {
				return nil, errors.New("not supported")
			}
			servers := map[string]any{}
			if args[1] == "add" {
				servers["downshift"] = map[string]any{"command": testBin, "args": McpServeArgs,
					"env": map[string]string{McpMarkerKey: McpMarkerValue}}
			}
			raw, err := json.Marshal(map[string]any{"mcpServers": servers})
			if err != nil {
				t.Fatal(err)
			}
			return nil, os.WriteFile(file, raw, 0o600)
		},
	}
}

// Each account has its own .claude.json, and a later run for the other one must
// not make --undo forget the registration of the first.
func TestSetupConfigDirRegistersAndUndoesMcpPerDirectory(t *testing.T) {
	e := newSetupEnv(t, ".claude", ".claude-work")
	work := e.path(".claude-work")
	in := func(file string, undo bool) func(*Options) {
		return func(o *Options) {
			o.Mcp, o.NoPlugin, o.Undo, o.Exec = true, true, undo, claudeCLIIn(t, file)
		}
	}
	workFile, homeFile := filepath.Join(work, ".claude.json"), e.path(".claude.json")
	if code, out, errOut := e.runIn(work, in(workFile, false)); code != 0 {
		t.Fatalf("work exit %d\n%s%s", code, out, errOut)
	}
	if _, err := os.Stat(homeFile); err == nil {
		t.Error("the default account's file was written")
	}
	if code, out, errOut := e.runIn("", in(homeFile, false)); code != 0 {
		t.Fatalf("default exit %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(e.read(".claude-work/settings.json"), testBin) {
		t.Fatal("the named directory was not wired")
	}
	if code, out, errOut := e.runIn(work, in(workFile, true)); code != 0 {
		t.Fatalf("undo exit %d\n%s%s", code, out, errOut)
	}
	if entry, err := ReadClaudeEntry(workFile); err != nil || entry.Found {
		t.Errorf("undo kept the entry of the named directory: %+v %v", entry, err)
	}
	if raw, _ := os.ReadFile(filepath.Join(work, "settings.json")); strings.Contains(string(raw), testBin) {
		t.Error("undo took the other account's run for the last one and kept the hooks")
	}
	if entry, err := ReadClaudeEntry(homeFile); err != nil || !entry.Found {
		t.Errorf("undo removed the default account's entry: %+v %v", entry, err)
	}
}

// Resolve moves the paths a row with ConfigDirEnv uses today. A row that adds
// the variable and one of these fields needs moveTo to learn it.
func TestConfigDirEnvRowsUseOnlyMovedPaths(t *testing.T) {
	for _, tg := range Targets {
		if tg.ConfigDirEnv != "" && (len(tg.Files) > 0 || tg.Agents != nil || len(tg.FeatureFlags) > 0 || tg.Registry != "") {
			t.Errorf("%s: moveTo does not move Files, Agents, FeatureFlags or Registry", tg.Name)
		}
	}
}
