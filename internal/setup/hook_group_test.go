// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// Repointing the old commands must not make the next hook lose sight of them,
// whatever the running binary is called (a release asset, a build under test).
func TestSetupOneEntryPerHookForAnyBinaryName(t *testing.T) {
	const file = ".gemini/config/hooks.json"
	const old = `{"PreToolUse":[{"matcher":"invoke_subagent","command":"/old/downshift antigravity"},{"matcher":"run_command","command":"/old/downshift antigravity"}]}`
	for _, bin := range []string{testBin, "/new/downshift-dev", "/new dir/downshift_darwin_arm64"} {
		// Old flat entries beside a group the running binary already wrote.
		mixed := strings.TrimSuffix(old, `}`) + `,"downshift-model-router":{"PreToolUse":[{"matcher":"invoke_subagent","hooks":[{"command":"` +
			QuoteCommand(bin, "antigravity") + `"}]}]}}`
		if strings.Contains(bin, " ") {
			mixed = old // a quoted path needs JSON escaping; covered by the other names
		}
		for _, before := range []string{"", old, mixed} {
			e := newSetupEnv(t, ".gemini")
			e.bin = bin
			if before != "" {
				e.write(file, before)
			}
			var first string
			for run := range 2 {
				if code, out, errOut := e.run("antigravity", "--yes"); code != 0 {
					t.Fatalf("exit %d\n%s%s", code, out, errOut)
				}
				got := e.read(file)
				for _, matcher := range []string{`"invoke_subagent"`, `"run_command"`} {
					if n := strings.Count(got, matcher); n != 1 {
						t.Fatalf("%s, migrating=%v, run %d: %d entries for %s\n%s", bin, before != "", run+1, n, matcher, got)
					}
				}
				if run == 1 && got != first {
					t.Fatalf("%s: second run changed the file\n%s", bin, got)
				}
				first = got
			}
		}
	}
}

func TestSetupAntigravityNamedHookShape(t *testing.T) {
	const file = ".gemini/config/hooks.json"
	const oldCmd = "/old/downshift antigravity"
	cmd := testBin + " antigravity"
	entry := func(matcher, command string) string {
		c, _ := json.Marshal(command)
		return `{"matcher":"` + matcher + `","hooks":[{"type":"command","command":` + string(c) + `}]}`
	}
	flat := func(matcher, command string) string {
		c, _ := json.Marshal(command)
		return `{"matcher":"` + matcher + `","command":` + string(c) + `}`
	}
	route, shell := entry("invoke_subagent", cmd), entry("run_command", cmd)
	preInv := func(command string) string {
		c, _ := json.Marshal(command)
		return `{"type":"command","command":` + string(c) + `}`
	}
	ours := `"downshift-model-router":{"PreToolUse":[` + route + `,` + shell + `],"PreInvocation":[` + preInv(cmd) + `]}`
	foreign := `"mine":{"PreToolUse":[` + flat("run_command", "/x/guard") + `]}`
	timed := strings.Replace(route, "}]}", `,"timeout":5}]}`, 1)

	for _, tc := range []struct{ name, before, want string }{
		{"fresh", "", `{` + ours + `}`},
		{"existing named group",
			`{"downshift-model-router":{"enabled":true,"PreToolUse":[` + entry("invoke_subagent|spawn_agent", oldCmd) + `]},"other":{"Stop":[{"command":"/x/s"}]}}`,
			`{"downshift-model-router":{"enabled":true,"PreToolUse":[` + entry("invoke_subagent|spawn_agent", cmd) + `,` + shell + `],"PreInvocation":[` + preInv(cmd) + `]},"other":{"Stop":[{"command":"/x/s"}]}}`},
		{"old top level",
			`{"PreToolUse":[` + flat("invoke_subagent", oldCmd) + `,` + flat("run_command", oldCmd) + `]}`,
			`{` + ours + `}`},
		{"old top level beside a foreign entry",
			`{"PreToolUse":[` + flat("invoke_subagent", oldCmd) + `,` + flat("run_command", "/x/guard") + `]}`,
			`{"PreToolUse":[` + flat("run_command", "/x/guard") + `],` + ours + `}`},
		{"old top level duplicating the named group",
			`{"PreToolUse":[` + flat("invoke_subagent|spawn_agent", oldCmd) + `],"downshift-model-router":{"PreToolUse":[` + route + `]}}`,
			`{` + ours + `}`},
		{"flat entry inside the group keeps its fields",
			`{"downshift-model-router":{"PreToolUse":[{"matcher":"invoke_subagent","command":"/old/downshift antigravity","timeout":5}],"PreInvocation":[{"type":"command","command":"/old/downshift antigravity","timeout":5}]}}`,
			`{"downshift-model-router":{"PreToolUse":[` + timed + `,` + shell + `],"PreInvocation":[{"type":"command","command":` + func() string { c, _ := json.Marshal(cmd); return string(c) }() + `,"timeout":5}]}}`},
		{"top-level PreInvocation moves into named group without wrapper",
			`{"PreInvocation":[{"type":"command","command":"/old/downshift antigravity","timeout":5}]}`,
			`{"downshift-model-router":{"PreToolUse":[` + route + `,` + shell + `],"PreInvocation":[{"type":"command","command":` + func() string { c, _ := json.Marshal(cmd); return string(c) }() + `,"timeout":5}]}}`},
		{"nested PreInvocation inside group is flattened",
			`{"downshift-model-router":{"PreInvocation":[{"hooks":[{"type":"command","command":"/old/downshift antigravity","timeout":5}]}]}}`,
			`{"downshift-model-router":{"PreInvocation":[{"type":"command","command":` + func() string { c, _ := json.Marshal(cmd); return string(c) }() + `,"timeout":5}],"PreToolUse":[` + route + `,` + shell + `]}}`},
		{"foreign hook", `{` + foreign + `}`, `{` + foreign + `,` + ours + `}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newSetupEnv(t, ".gemini")
			if tc.before != "" {
				e.write(file, tc.before)
			}
			if code, out, errOut := e.run("antigravity", "--yes"); code != 0 {
				t.Fatalf("exit %d\n%s%s", code, out, errOut)
			}
			first := e.read(file)
			if got, want := parseDoc(t, first), parseDoc(t, tc.want); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %s\nwant %s", first, tc.want)
			}
			if code, out, errOut := e.run("antigravity", "--yes"); code != 0 || e.read(file) != first {
				t.Fatalf("second run changed the file: exit %d\n%s%s", code, out, errOut)
			}
			if tc.before == "" {
				return
			}
			if code, out, errOut := e.run("antigravity", "--undo", "--yes"); code != 0 || e.read(file) != tc.before {
				t.Errorf("undo: exit %d\n%s%s\n%s", code, out, errOut, e.read(file))
			}
		})
	}
}
