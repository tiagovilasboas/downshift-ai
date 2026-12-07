// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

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
	ours := `"downshift-model-router":{"PreToolUse":[` + route + `,` + shell + `]}`
	foreign := `"mine":{"PreToolUse":[` + flat("run_command", "/x/guard") + `]}`
	timed := strings.Replace(route, "}]}", `,"timeout":5}]}`, 1)

	for _, tc := range []struct{ name, before, want string }{
		{"fresh", "", `{` + ours + `}`},
		{"existing named group",
			`{"downshift-model-router":{"enabled":true,"PreToolUse":[` + entry("invoke_subagent|spawn_agent", oldCmd) + `]},"other":{"Stop":[{"command":"/x/s"}]}}`,
			`{"downshift-model-router":{"enabled":true,"PreToolUse":[` + entry("invoke_subagent|spawn_agent", cmd) + `,` + shell + `]},"other":{"Stop":[{"command":"/x/s"}]}}`},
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
			`{"downshift-model-router":{"PreToolUse":[{"matcher":"invoke_subagent","command":"/old/downshift antigravity","timeout":5}]}}`,
			`{"downshift-model-router":{"PreToolUse":[` + timed + `,` + shell + `]}}`},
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
