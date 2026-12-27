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
)

// writeDenySession writes one Claude Code main-session log that started at
// start, loaded tools (200-char descriptions) and ran turns API turns.
func writeDenySession(t *testing.T, path string, start time.Time, turns int, tools ...string) {
	t.Helper()
	defs := make([]string, len(tools))
	for i, n := range tools {
		defs[i] = fmt.Sprintf(`{"name":%q,"description":%q}`, n, strings.Repeat("d", 200))
	}
	lines := []string{
		fmt.Sprintf(`{"type":"api-request-shape","shapeHash":"h","timestamp":%q,"shape":{"tools":[%s]}}`, start.Format(time.RFC3339), strings.Join(defs, ",")),
		`{"type":"api-request","shapeHash":"h"}`,
	}
	for i := 0; i < turns; i++ {
		lines = append(lines, fmt.Sprintf(`{"type":"assistant","message":{"id":"m%d","usage":{"input_tokens":500}}}`, i))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// The report prices a denied tool from the session that still loaded it, per
// turn of the later session without it, and marks the row as an estimate.
func TestReportToolDenyEstimate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".claude", "projects", "p")
	now := time.Now()
	writeDenySession(t, filepath.Join(dir, "old.jsonl"), now.AddDate(0, 0, -10), 2, "Bash", "WebFetch")
	writeDenySession(t, filepath.Join(dir, "new.jsonl"), now.Add(-time.Hour), 3, "Bash")
	settings := filepath.Join(home, ".claude", "settings.json")
	if err := os.WriteFile(settings, []byte(`{"permissions":{"deny":["WebFetch"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	if code := runReport([]string{"--days=7", "--json"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	var got struct {
		ToolDeny []struct {
			Harness   string   `json:"harness"`
			Estimated bool     `json:"estimated"`
			Chars     int64    `json:"chars"`
			Turns     int      `json:"turns"`
			Tools     []string `json:"tools"`
		} `json:"tool_deny_estimated"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.ToolDeny) != 1 {
		t.Fatalf("tool_deny_estimated = %+v, want one harness", got.ToolDeny)
	}
	e := got.ToolDeny[0]
	wantChars := int64(3 * len(`{"name":"WebFetch","description":""}`+strings.Repeat("d", 200)))
	if !e.Estimated || e.Turns != 3 || e.Chars != wantChars || strings.Join(e.Tools, ",") != "WebFetch" {
		t.Fatalf("estimate = %+v, want estimated, 3 turns, %d chars, WebFetch", e, wantChars)
	}

	out.Reset()
	if code := runReport([]string{"--days=7", "--text", "--full"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	for _, want := range []string{"tool deny (estimated):", "over 3 turns, 1 tool (WebFetch)", "not billable tokens", "tools-deny-study-2026-12-09"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("text report lacks %q:\n%s", want, out.String())
		}
	}
}

// Without a denied tool name in the settings the logs are not priced and the
// report shows no tool-deny row.
func TestReportToolDenyNoDenyList(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".claude", "projects", "p")
	now := time.Now()
	writeDenySession(t, filepath.Join(dir, "old.jsonl"), now.AddDate(0, 0, -10), 2, "Bash", "WebFetch")
	writeDenySession(t, filepath.Join(dir, "new.jsonl"), now.Add(-time.Hour), 3, "Bash")
	settings := filepath.Join(home, ".claude", "settings.json")
	if err := os.WriteFile(settings, []byte(`{"permissions":{"deny":["Bash(rm:*)"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := runReport([]string{"--days=7", "--text", "--full"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if strings.Contains(out.String(), "tool deny") {
		t.Fatalf("tool-deny row without a denied tool:\n%s", out.String())
	}
}
