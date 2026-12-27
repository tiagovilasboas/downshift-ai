// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package shellwrap

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func TestNameOwnSession(t *testing.T) {
	oldOn, oldExe, oldEnv := configEnabled, resolveExecutable, getenv
	t.Cleanup(func() { SetEnvFuncs(oldOn, oldExe, oldEnv) })
	SetEnvFuncs(func() bool { return true }, nil, func(string) string { return "" })

	const tag = "TAG"
	for command, want := range map[string]string{
		"downshift note":                      "downshift note --session=TAG",
		"downshift note 'a; b && $c'":         "downshift note --session=TAG 'a; b && $c'",
		`downshift note "do not touch it's"`:  `downshift note --session=TAG "do not touch it's"`,
		"downshift note 'see --session docs'": "downshift note --session=TAG 'see --session docs'",
		"downshift note --clear":              "downshift note --session=TAG --clear",
		"downshift capsule":                   "downshift capsule --session=TAG",
		"downshift note --session=mine 'x'":   "",
		"downshift note 'x' -session mine":    "",
		"downshift note 'x' && rm -rf y":      "",
		"downshift note $(cat f)":             "",
		"downshift note \"$HOME\"":            "",
		"downshift note 'open":                "",
		"downshift notes":                     "",
		"downshift note\trm":                  "",
		"downshift report":                    "",
		"echo downshift note":                 "",
	} {
		got, ok := nameOwnSession(core.CursorCaps, command, tag)
		if got != want || ok != (want != "") {
			t.Errorf("%q: got %q %v, want %q", command, got, ok, want)
		}
	}

	if _, ok := nameOwnSession(core.CursorCaps, "downshift note", ""); ok {
		t.Error("a payload with no session must leave the command as written")
	}
	for _, n := range core.AllHarnessCaps() {
		_, ok := nameOwnSession(n.Caps, "downshift note", tag)
		if want := n.Harness == "cursor" || n.Harness == "antigravity" || n.Harness == "kiro"; ok != want {
			t.Errorf("%s: named = %v, want %v", n.Harness, ok, want)
		}
	}
	SetEnvFuncs(nil, nil, func(k string) string {
		if k == execwrap.KillSwitchEnv {
			return "0"
		}
		return ""
	})
	if _, ok := nameOwnSession(core.CursorCaps, "downshift note", tag); ok {
		t.Error("the kill switch must leave the command as written")
	}
}
