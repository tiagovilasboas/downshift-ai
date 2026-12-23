// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hooktrust"
)

func TestCheckHookTrust(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hooks.json")
	if err := os.WriteFile(file, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	const matcher = "^Agent$"
	found := []wiredHook{
		{Spec: doctorHook{Event: "PreToolUse", Args: "codex", Required: true}, Command: "/bin/downshift codex", Matcher: matcher},
		{Spec: doctorHook{Event: "PostToolUse", Args: "end codex"}, Command: "/bin/downshift end codex", Matcher: matcher},
	}
	listed := func(edit func(route, end *hooktrust.Hook)) []hooktrust.Hook {
		route := hooktrust.Hook{Event: "preToolUse", Matcher: matcher, Command: "/bin/downshift codex", SourcePath: file, Enabled: true, TrustStatus: hooktrust.Trusted}
		end := hooktrust.Hook{Event: "postToolUse", Matcher: matcher, Command: "/bin/downshift end codex", SourcePath: file, Enabled: true, TrustStatus: hooktrust.Trusted}
		// Another tool's untrusted hook must never be counted as ours.
		other := hooktrust.Hook{Event: "preToolUse", Matcher: matcher, Command: "/bin/other", SourcePath: file, Enabled: true, TrustStatus: hooktrust.Untrusted}
		edit(&route, &end)
		return []hooktrust.Hook{route, end, other}
	}
	cases := []struct {
		name, status, detail string
		edit                 func(route, end *hooktrust.Hook)
		err                  error
	}{
		{name: "trusted", status: doctorOK, detail: "2 Downshift hooks trusted"},
		{name: "managed", status: doctorOK, edit: func(r, _ *hooktrust.Hook) { r.TrustStatus = hooktrust.Managed }},
		{name: "untrusted", status: doctorFail, detail: "untrusted", edit: func(r, _ *hooktrust.Hook) { r.TrustStatus = hooktrust.Untrusted }},
		{name: "modified", status: doctorFail, detail: "modified", edit: func(r, _ *hooktrust.Hook) { r.TrustStatus = hooktrust.Modified }},
		{name: "disabled", status: doctorFail, detail: "disabled", edit: func(r, _ *hooktrust.Hook) { r.Enabled = false }},
		{name: "optional untrusted", status: doctorWarn, detail: "end codex untrusted", edit: func(_, e *hooktrust.Hook) { e.TrustStatus = hooktrust.Untrusted }},
		{name: "other source file", status: doctorWarn, detail: "not listed", edit: func(r, _ *hooktrust.Hook) { r.SourcePath = "/elsewhere/hooks.json" }},
		{name: "other matcher", status: doctorWarn, detail: "not listed", edit: func(r, _ *hooktrust.Hook) { r.Matcher = "^Bash$" }},
		{name: "unknown status", status: doctorWarn, detail: "new", edit: func(r, _ *hooktrust.Hook) { r.TrustStatus = "new" }},
		{name: "server error", status: doctorWarn, detail: "not verified: boom", err: errors.New("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.edit == nil {
				tc.edit = func(_, _ *hooktrust.Hook) {}
			}
			env := doctorEnv{ListHooks: func(context.Context, string, string) ([]hooktrust.Hook, error) {
				return listed(tc.edit), tc.err
			}}
			var rows []doctorCheck
			add := func(id, status, detail, fix string) {
				rows = append(rows, doctorCheck{ID: id, Status: status, Detail: detail, Fix: fix})
			}
			nc := core.NamedCaps{Harness: "h", Caps: core.HarnessCapabilities{HookTrustCommand: "h"}}
			checkHookTrust(add, env, nc, doctorWiring{Activate: "run /hooks"}, file, found)
			if len(rows) != 1 || rows[0].ID != "hook trust" || rows[0].Status != tc.status || !strings.Contains(rows[0].Detail, tc.detail) {
				t.Fatalf("rows = %+v", rows)
			}
			if (rows[0].Fix == "") != (tc.status == doctorOK) {
				t.Fatalf("fix = %q", rows[0].Fix)
			}
		})
	}
}

// The row follows the harness's declared trust gate and starts the server only
// when a Downshift hook is wired.
func TestHookTrustThroughReport(t *testing.T) {
	calls := 0
	report := func(t *testing.T, command string) *doctorReport {
		home := t.TempDir()
		t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
		hooks := map[string]any{"hooks": map[string]any{"PreToolUse": []any{map[string]any{
			"matcher": "(^Agent$|.*spawn_agent$)",
			"hooks":   []any{map[string]any{"type": "command", "command": command}},
		}}}}
		data, err := json.Marshal(hooks)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o700); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(home, ".codex", "hooks.json")
		if err := os.WriteFile(file, data, 0o600); err != nil {
			t.Fatal(err)
		}
		env := defaultDoctorEnv(nil)
		env.Home, env.Harness = home, "codex"
		env.ListHooks = func(context.Context, string, string) ([]hooktrust.Hook, error) {
			calls++
			return []hooktrust.Hook{{Event: "preToolUse", Matcher: "(^Agent$|.*spawn_agent$)", Command: command, SourcePath: file, Enabled: true, TrustStatus: hooktrust.Untrusted}}, nil
		}
		return buildDoctorReport(env)
	}
	row := func(r *doctorReport) string {
		for _, c := range r.Checks {
			if c.ID == "hook trust" {
				return c.Status
			}
		}
		return ""
	}
	if got := row(report(t, "downshift codex")); got != doctorFail {
		t.Fatalf("wired: row = %q", got)
	}
	calls = 0
	if got := row(report(t, "/bin/other")); got != "" || calls != 0 {
		t.Fatalf("unwired: row = %q, calls = %d", got, calls)
	}
}
