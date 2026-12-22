// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
	"github.com/tiagovilasboas/downshift-ai/internal/contextopt"
	"github.com/tiagovilasboas/downshift-ai/internal/contextopt/providers/headroom"
	"github.com/tiagovilasboas/downshift-ai/internal/contextopt/providers/native"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

func lookPathOf(have ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, h := range have {
			if h == name {
				return "/opt/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func TestCheckGraphify(t *testing.T) {
	cases := []struct {
		name     string
		lookPath func(string) (string, error)
		verbose  bool
		rows     int
		want     string
	}{
		{"no lookPath", nil, true, 0, ""},
		{"graphify found", lookPathOf("graphify", "serena"), false, 1, "graphify found at /opt/bin/graphify"},
		{"serena found", lookPathOf("serena"), false, 1, "serena found at /opt/bin/serena"},
		{"none, quiet", lookPathOf(), false, 0, ""},
		{"none, verbose", lookPathOf(), true, 1, "optional, not installed: uv tool install graphifyy"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep := &doctorReport{}
			checkGraphify(rep, doctorEnv{LookPath: tc.lookPath, Verbose: tc.verbose})
			if len(rep.Checks) != tc.rows {
				t.Fatalf("rows %+v", rep.Checks)
			}
			if tc.rows == 0 {
				return
			}
			c := rep.Checks[0]
			wantStatus(t, c, doctorOK)
			if c.ID != "code indexer" || !strings.Contains(c.Detail, tc.want) {
				t.Fatalf("check %+v", c)
			}
		})
	}
}

func TestCheckCompanionProxy(t *testing.T) {
	cases := []struct {
		name   string
		get    func(context.Context, string) (int, error)
		port   string
		rows   int
		status string
		want   string
	}{
		{"no probe wired", nil, "", 0, "", ""},
		{"answers", func(context.Context, string) (int, error) { return 200, nil }, "", 1, doctorOK, "127.0.0.1:8787/livez, the headroom proxy port (not verified to be headroom)"},
		{"down", func(context.Context, string) (int, error) { return 0, errors.New("refused") }, "", 1, doctorWarn, "does not answer"},
		{"configured port", func(context.Context, string) (int, error) { return 0, errors.New("refused") }, "9100", 1, doctorWarn, "127.0.0.1:9100"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep := &doctorReport{}
			env := doctorEnv{Getenv: func(k string) string {
				if k == headroom.PortEnv {
					return tc.port
				}
				return ""
			}}
			checkCompanionProxy(rep, env, &headroom.Provider{HTTPGet: tc.get})
			if len(rep.Checks) != tc.rows {
				t.Fatalf("rows %+v", rep.Checks)
			}
			if tc.rows == 0 {
				return
			}
			c := rep.Checks[0]
			wantStatus(t, c, tc.status)
			if !strings.Contains(c.Detail, tc.want) {
				t.Fatalf("detail %q", c.Detail)
			}
			if tc.status == doctorWarn && c.Fix == "" {
				t.Fatal("a warn needs a fix")
			}
		})
	}
	// A companion without a probe adds nothing.
	rep := &doctorReport{}
	checkCompanionProxy(rep, doctorEnv{}, fakeHeadroomNoProbe{})
	if len(rep.Checks) != 0 {
		t.Fatalf("rows %+v", rep.Checks)
	}
}

// fakeHeadroomNoProbe is a provider without CheckProxy.
type fakeHeadroomNoProbe struct{ contextopt.Provider }

func (fakeHeadroomNoProbe) ID() string { return "x" }

// Setup prints the missing companions, with the install command and the
// Headroom privacy note, and runs nothing: Exec.Run must never be called.
func TestRecommendCompanions(t *testing.T) {
	cases := []struct {
		name     string
		lookPath func(string) (string, error)
		want     []string
		absent   []string
	}{
		{"no lookPath", nil, nil, []string{"Optional companions"}},
		{"both missing", lookPathOf(), []string{"Headroom", "headroom-ai[all]", "HEADROOM_BEACON=off", "Graphify", "uv tool install graphifyy"}, nil},
		{"headroom present", lookPathOf("headroom"), []string{"Graphify"}, []string{"headroom-ai"}},
		{"another indexer present", lookPathOf("serena"), []string{"Headroom"}, []string{"Graphify"}},
		{"both present", lookPathOf("headroom", "graphify"), nil, []string{"Optional companions"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			ran := false
			o := setup.Options{Out: &out, Yes: true, Exec: setup.Exec{LookPath: tc.lookPath, Run: func(string, ...string) ([]byte, error) {
				ran = true
				return nil, nil
			}}}
			recommendCompanions(o)
			if ran {
				t.Fatal("setup must never run an install command")
			}
			for _, w := range tc.want {
				if !strings.Contains(out.String(), w) {
					t.Errorf("missing %q in:\n%s", w, out.String())
				}
			}
			for _, a := range tc.absent {
				if strings.Contains(out.String(), a) {
					t.Errorf("unexpected %q in:\n%s", a, out.String())
				}
			}
		})
	}
}

// doctor's context section emits the rows of its two companion checks.
func TestCheckContextEmitsCompanionRows(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	t.Setenv(paths.EnvStateDir, t.TempDir())
	cfg := contextopt.DefaultConfig()
	cfg.Companion = "headroom"
	if err := contextopt.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	p := &headroom.Provider{
		LookPath:      lookPathOf("headroom"),
		CommandRunner: func(context.Context, string, ...string) ([]byte, error) { return []byte("headroom 0.40.0"), nil },
		HTTPGet:       func(context.Context, string) (int, error) { return 200, nil },
	}
	rep := &doctorReport{}
	checkContext(rep, doctorEnv{LookPath: lookPathOf("graphify"), Companions: func() []contextopt.Provider { return []contextopt.Provider{p} }})
	seen := map[string]bool{}
	for _, c := range rep.Checks {
		seen[c.ID] = true
	}
	for _, id := range []string{"companion proxy", "code indexer"} {
		if !seen[id] {
			t.Errorf("no %q row: %+v", id, rep.Checks)
		}
	}
}

// A real setup run recommends the missing companions; --undo does not.
func TestSetupUndoPrintsNoRecommendations(t *testing.T) {
	e := newSetupEnv(t, ".claude")
	testenv.SetHome(t, e.home)
	t.Setenv(paths.EnvStateDir, t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	for _, undo := range []bool{false, true} {
		var out bytes.Buffer
		o := setup.Options{Home: e.home, Binary: testBin, SkipDiscovery: true, Yes: true, Undo: undo, Names: []string{"claude-code"}, In: strings.NewReader(""), Out: &out, Err: &out,
			Exec: setup.Exec{LookPath: lookPathOf(), Run: func(string, ...string) ([]byte, error) { return nil, errors.New("no CLI in tests") }}}
		if code := setupRun(o); code != 0 {
			t.Fatalf("undo=%v: exit %d\n%s", undo, code, out.String())
		}
		if got := strings.Contains(out.String(), "Optional companions"); got == undo {
			t.Fatalf("undo=%v: recommendations printed = %v\n%s", undo, got, out.String())
		}
	}
}

func TestWriteOwnSavings(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want string
	}{
		{"figure", `{"schema_version":2,"lifetime":{"tokens_saved":1200,"tokens_before":5000,"calls":7,"cost_usd":3.1}}`, "1200 tokens saved of 5000 over 7 calls"},
		{"unreadable", `headroom 2.0.0`, "own savings: unavailable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := &headroom.Provider{
				LookPath:      lookPathOf("headroom"),
				CommandRunner: func(context.Context, string, ...string) ([]byte, error) { return []byte(tc.out), nil },
			}
			var w bytes.Buffer
			writeOwnSavings(context.Background(), &w, p)
			got := w.String()
			if !strings.Contains(got, tc.want) {
				t.Fatalf("got %q", got)
			}
			if strings.Contains(got, "$") || strings.Contains(strings.ToLower(got), "usd") {
				t.Fatalf("no dollar figures: %q", got)
			}
		})
	}
}

// End to end: with Headroom recorded, `context status` prints Headroom's own
// token line from its schema-2 JSON and none of its cost fields.
func TestRunContextStatusHeadroomOwnSavings(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	prev := contextRegistry
	contextRegistry = func() *contextopt.Registry {
		reg := contextopt.NewRegistry()
		reg.Register(native.NewProvider(compressor.ModeObserve))
		reg.Register(&headroom.Provider{
			LookPath: lookPathOf("headroom"),
			CommandRunner: func(_ context.Context, _ string, args ...string) ([]byte, error) {
				if len(args) > 0 && args[0] == "savings" {
					return []byte(`{"schema_version":2,"lifetime":{"tokens_saved":1032,"tokens_before":60242,"cost_usd":4.2,"cost_effective_usd":3.9,"calls":2}}`), nil
				}
				return []byte("headroom 0.40.0"), nil
			},
		})
		return reg
	}
	t.Cleanup(func() { contextRegistry = prev })

	if rc, _, errOut := run(t, "enable", "headroom"); rc != 0 {
		t.Fatalf("enable headroom: rc=%d %s", rc, errOut)
	}
	rc, out, _ := run(t, "status")
	if rc != 0 || !strings.Contains(out, "headroom's own savings") || !strings.Contains(out, "1032 tokens saved of 60242 over 2 calls") || !strings.Contains(out, "not added to Downshift's totals") {
		t.Fatalf("rc=%d status:\n%s", rc, out)
	}
	if strings.Contains(out, "$") || strings.Contains(strings.ToLower(out), "usd") {
		t.Fatalf("no cost figures in status:\n%s", out)
	}
}
