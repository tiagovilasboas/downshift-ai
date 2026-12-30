// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mcpDenyFixture has 10 sessions that carry a heavy server nobody called, a heavy
// one called in one session and a tiny one nobody called.
func mcpDenyFixture(t *testing.T) denyFixture {
	t.Helper()
	f := newDenyFixture(t, 0, true)
	dir := filepath.Join(f.home, ".claude", "projects", "p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	tool := func(n string, size int) string {
		return fmt.Sprintf(`{"name":%q,"description":%q}`, n, strings.Repeat("d", size))
	}
	for i := range 10 {
		call := "Bash"
		if i == 0 {
			call = "mcp__used__t"
		}
		log := fmt.Sprintf(`{"type":"user","cwd":%q}
{"type":"api-request-shape","shapeHash":"h","shape":{"tools":[%s]}}
{"type":"api-request","shapeHash":"h"}
{"type":"assistant","message":{"id":"m","content":[{"type":"tool_use","name":%q}],"usage":{"input_tokens":500}}}
`, f.proj, strings.Join([]string{tool("Bash", 200), tool("mcp__idle__t", 5000), tool("mcp__used__t", 6000), tool("mcp__tiny__t", 10), tool("mcp__*__t", 5000)}, ","), call)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("s%d.jsonl", i)), []byte(log), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// Servers are always shown with their use, and denied only with --mcp: a
// server that was called, or that weighs next to nothing, never is.
func TestToolsDenyMCPServers(t *testing.T) {
	f := mcpDenyFixture(t)
	code, out, _ := f.run(t, "", "--yes")
	if code != 0 || !strings.Contains(out, "called in 0 of 10 sessions") || !strings.Contains(out, "called in 1 of 10 sessions") || !strings.Contains(out, "--mcp") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	if _, err := os.Stat(f.local()); err == nil {
		t.Fatal("a server was denied without --mcp")
	}
	if code, out, errs := f.run(t, "", "--mcp", "--yes"); code != 0 {
		t.Fatalf("code %d: %s%s", code, out, errs)
	}
	if got := denyList(t, f.local()); fmt.Sprint(got) != "[mcp__idle__*]" {
		t.Fatalf("deny list = %v", got)
	}
}

func TestDoctorWarnsAboutUnusedMCPServers(t *testing.T) {
	f := mcpDenyFixture(t)
	row := func() (doctorCheck, bool) {
		rep := &doctorReport{}
		checkUnusedTools(rep, doctorEnv{Home: f.home})
		for _, c := range rep.Checks {
			if c.ID == "unused-mcp-servers" {
				return c, true
			}
		}
		return doctorCheck{}, false
	}
	c, ok := row()
	if !ok || c.Status != doctorWarn || !strings.Contains(c.Detail, "mcp__idle__*") || strings.Contains(c.Detail, "used__*") || !strings.Contains(c.Fix, "--mcp --dry-run") {
		t.Fatalf("ok=%v row=%+v", ok, c)
	}
	settings := filepath.Join(f.home, ".claude", "settings.json")
	if err := os.WriteFile(settings, []byte(`{"permissions":{"deny":["mcp__idle__*"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if c, ok := row(); ok {
		t.Fatalf("a denied server is reported again: %+v", c)
	}
}
