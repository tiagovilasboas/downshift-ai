// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

func TestDoctorHarnessFilter(t *testing.T) {
	f := newDoctorFixture(t)
	if err := os.MkdirAll(filepath.Join(f.home, ".codex"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.home, ".codex", "config.toml"), []byte("# downshift:mcp:begin\n[mcp_servers.downshift]\ncommand = \"downshift\"\n# downshift:mcp:end\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f.env.Harness = "codex"
	rep := buildDoctorReport(f.env)
	if c, ok := findCheck(rep, "codex", "codex mcp registered"); !ok || c.Status != doctorOK {
		t.Fatalf("missing codex MCP registration: %+v", c)
	}
	data, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}
	var decoded doctorReport
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, c := range decoded.Checks {
		if c.Harness != "" && c.Harness != "codex" {
			t.Fatalf("unexpected harness %q", c.Harness)
		}
	}
	for _, h := range decoded.NotDetected {
		if h != "codex" {
			t.Fatalf("unexpected skipped harness %q", h)
		}
	}
	var out, errOut bytes.Buffer
	if code := runDoctor([]string{"--harness", "unknown-harness"}, &out, &errOut, nil); code != 2 || !strings.Contains(errOut.String(), "unknown harness") {
		t.Fatalf("code %d, error %q", code, errOut.String())
	}
}

func TestDoctorMcpRowsStayInOwnHarnessSection(t *testing.T) {
	f := newDoctorFixture(t)
	testenv.SetHome(t, f.home)
	prev := doctorMcpCheck
	doctorMcpCheck = checkClaudeCodeMcp
	t.Cleanup(func() { doctorMcpCheck = prev })

	// Wired active harnesses: claude-code, codex, antigravity, opencode.
	writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), claudeSettings(f.bin))
	writeFile(t, filepath.Join(f.home, ".codex", "hooks.json"),
		fmt.Sprintf(`{"hooks":{"PreToolUse":[{"matcher":"x","hooks":[{"type":"command","command":"%s codex"}]}]}}`, f.bin))
	writeFile(t, filepath.Join(f.home, ".codex", "config.toml"),
		"# downshift:mcp:begin\n[mcp_servers.downshift]\ncommand = \"downshift\"\n# downshift:mcp:end\n")
	writeFile(t, filepath.Join(f.home, ".gemini", "config", "hooks.json"),
		fmt.Sprintf(`{"downshift-model-router":{"PreToolUse":[{"matcher":"x","hooks":[{"type":"command","command":"%s antigravity"}]}]}}`, f.bin))
	writeFile(t, filepath.Join(f.home, ".gemini", "config", "mcp_config.json"),
		`{"mcpServers":{"downshift":{"command":"downshift"}}}`)
	installBridge(t, f.home)
	writeFile(t, filepath.Join(f.home, ".config", "opencode", "opencode.jsonc"),
		`{"mcp":{"downshift":{"type":"local","command":["downshift"]}}}`)
	// Inactive harness: must not leak into claude-code.
	writeFile(t, filepath.Join(f.home, ".kiro", "settings", "mcp.json"),
		`{"mcpServers":{"downshift":{"command":"downshift"}}}`)

	ts := f.started.Add(-time.Hour).Format(time.RFC3339Nano)
	events := strings.Join([]string{
		fmt.Sprintf(`{"correlation_id":"c1","timestamp":%q,"harness":"claude-code","source":"hook","verdict":"OK","outcome":"allow"}`, ts),
		fmt.Sprintf(`{"correlation_id":"x1","timestamp":%q,"harness":"codex","source":"hook","verdict":"OK","outcome":"allow"}`, ts),
		fmt.Sprintf(`{"correlation_id":"a1","timestamp":%q,"harness":"antigravity","source":"hook","verdict":"OK","outcome":"allow"}`, ts),
		fmt.Sprintf(`{"correlation_id":"o1","timestamp":%q,"harness":"opencode","source":"hook","verdict":"OK","outcome":"allow"}`, ts),
	}, "\n") + "\n"
	writeFile(t, filepath.Join(f.home, ".downshift", "events.jsonl"), events)

	rep := buildDoctorReport(f.env)
	for _, h := range []string{"codex", "antigravity", "opencode"} {
		wantID := h + " mcp registered"
		count := 0
		for _, c := range rep.Checks {
			if c.ID == wantID {
				count++
				if c.Harness != h {
					t.Errorf("%q placed under harness %q, want %q", c.ID, c.Harness, h)
				}
			}
		}
		if count != 1 {
			t.Errorf("%q appeared %d times, want 1", wantID, count)
		}
	}
	for _, c := range rep.Checks {
		if c.Harness == "claude-code" && strings.HasPrefix(c.ID, "kiro ") {
			t.Errorf("inactive kiro row leaked into claude-code: %+v", c)
		}
	}

	// Filtering to a wired harness must not emit a duplicate MCP row.
	f.env.Harness = "codex"
	repCodex := buildDoctorReport(f.env)
	count := 0
	for _, c := range repCodex.Checks {
		if c.ID == "codex mcp registered" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("filtered codex report emitted %d codex mcp registered rows, want 1", count)
	}
}
