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

func fcRowFor(t *testing.T, home string) doctorCheck {
	t.Helper()
	rep := &doctorReport{}
	checkFixedContext(rep, doctorEnv{Home: home})
	for _, c := range rep.Checks {
		if c.ID == "fixed context" && c.Harness == "claude-code" {
			return c
		}
	}
	t.Fatalf("no fixed context row for claude-code: %+v", rep.Checks)
	return doctorCheck{}
}

func fcWriteSession(t *testing.T, home string, withShape bool, resumed ...bool) {
	t.Helper()
	lines := []string{
		`{"type":"user","message":{"content":"hi"}}`,
	}
	if len(resumed) > 0 {
		lines = append(lines, `{"type":"user","message":{"content":"again"}}`)
	}
	if withShape {
		lines = append(lines,
			fmt.Sprintf(`{"type":"api-request-shape","shapeHash":"h","shape":{"system":[{"text":"%s"}],"tools":[]}}`, strings.Repeat("x", 4300)),
			`{"type":"api-request","shapeHash":"h"}`)
	}
	lines = append(lines,
		`{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":2000}}}`)
	if withShape {
		lines = append(lines, `{"type":"api-request","shapeHash":"h"}`)
	}
	lines = append(lines,
		`{"type":"assistant","message":{"id":"m2","usage":{"input_tokens":6000}}}`)
	dir := filepath.Join(home, ".claude", "projects", "p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "s.jsonl"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCheckFixedContextRows(t *testing.T) {
	empty := t.TempDir()
	if c := fcRowFor(t, empty); c.Status != doctorOK || c.Detail != "no session in the last 30 days" {
		t.Fatalf("no session: %+v", c)
	}
	unlogged := t.TempDir()
	fcWriteSession(t, unlogged, false)
	want := "1 session in 30 days, none logs its system prompt or tool definitions; nothing to measure"
	if c := fcRowFor(t, unlogged); c.Status != doctorOK || c.Detail != want {
		t.Fatalf("unlogged: %+v", c)
	}
	measured := t.TempDir()
	fcWriteSession(t, measured, true)
	want = "about 2K tokens of system prompt and tool definitions resent every turn (system 2K, built-in tools 0, MCP tools 0); 50% of input tokens over the last 1 session"
	if c := fcRowFor(t, measured); c.Status != doctorOK || c.Detail != want {
		t.Fatalf("measured: %+v", c)
	}
	resumed := t.TempDir()
	fcWriteSession(t, resumed, true, true)
	want = "about 4K characters of system prompt and tool definitions resent every turn (system 4K, built-in tools 0, MCP tools 0); tokens not estimated: no session among the last 1 session started fresh, so chars per token could not be measured"
	if c := fcRowFor(t, resumed); c.Status != doctorOK || c.Detail != want {
		t.Fatalf("not calibrated: %+v", c)
	}
}

func TestFmtK(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1K", 1499: "1K", 1500: "2K", 36000: "36K"} {
		if got := fmtK(n); got != want {
			t.Errorf("fmtK(%d) = %s, want %s", n, got, want)
		}
	}
}

func TestDoctor_VerboseOmitsOrphanFixedContextAndUnusedToolsForSkippedHarnesses(t *testing.T) {
	f := newDoctorFixture(t)
	// Make claude-code the only active harness (so other harnesses land in Inactive/NotDetected).
	writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), `{}`)
	f.env.Verbose = true
	f.env.Harness = ""
	rep := buildDoctorReport(f.env)
	for _, c := range rep.Checks {
		if (c.ID == "fixed context" || c.ID == "unused-tools") && isSkippedHarness(rep, c.Harness) {
			t.Errorf("orphan %s row emitted for skipped harness %q: %+v", c.ID, c.Harness, c)
		}
	}
}
