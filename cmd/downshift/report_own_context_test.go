// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
)

// The report prints the own-context line right after the tool-deny line, with
// the net phrase, and puts the same figure in the JSON.
func TestReportOwnContextNextToToolDeny(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".claude", "projects", "p")
	now := time.Now()
	writeDenySession(t, filepath.Join(dir, "old.jsonl"), now.AddDate(0, 0, -10), 2, "Bash", "WebFetch", "mcp__downshift__plan")
	writeDenySession(t, filepath.Join(dir, "new.jsonl"), now.Add(-time.Hour), 3, "Bash", "mcp__downshift__plan")
	settings := filepath.Join(home, ".claude", "settings.json")
	if err := os.WriteFile(settings, []byte(`{"permissions":{"deny":["WebFetch"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	if code := runReport([]string{"--days=7", "--json"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	var got struct {
		Own []struct {
			Harness      string `json:"harness"`
			Estimated    bool   `json:"estimated"`
			PerTurnChars int64  `json:"per_turn_chars"`
			Chars        int64  `json:"chars"`
			Turns        int    `json:"turns"`
		} `json:"own_context_estimated"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Own) != 1 || !got.Own[0].Estimated || got.Own[0].Turns != 3 ||
		got.Own[0].PerTurnChars <= 0 || got.Own[0].Chars != got.Own[0].PerTurnChars*3 {
		t.Fatalf("own_context_estimated = %+v, want one estimated harness over 3 turns", got.Own)
	}

	out.Reset()
	if code := runReport([]string{"--days=7", "--text", "--full"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	lines := strings.Split(out.String(), "\n")
	deny := -1
	for i, l := range lines {
		if strings.Contains(l, "tool deny (estimated):") {
			deny = i
		}
	}
	if deny < 0 || deny+1 >= len(lines) || !strings.Contains(lines[deny+1], "Downshift's own context (estimated):") {
		t.Fatalf("own-context line not right after the tool-deny line:\n%s", out.String())
	}
	for _, want := range []string{"MCP tool definitions only", "skills, MCP instructions and mod agents not measured", "not billable tokens", "(no calibrated ratio)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("text report lacks %q:\n%s", want, out.String())
		}
	}
}

// With no Downshift definition in any log the report shows no own-context row.
func TestReportOwnContextAbsent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	writeDenySession(t, filepath.Join(home, ".claude", "projects", "p", "s.jsonl"), time.Now().Add(-time.Hour), 3, "Bash")
	var out, errb bytes.Buffer
	if code := runReport([]string{"--days=7", "--text", "--full"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if strings.Contains(out.String(), "own context") {
		t.Fatalf("own-context row without Downshift tools:\n%s", out.String())
	}
}

// The net phrase needs a token figure on both sides, is signed, and is marked
// as an estimate of estimates.
func TestOwnContextNet(t *testing.T) {
	deny := []accounting.ToolDenyEstimate{{Harness: "claude-code", CacheReadTokens: 50000}}
	own := []accounting.OwnContextEstimate{{Harness: "claude-code", CacheReadTokens: 20000}}
	if got := ownContextNet("claude-code", deny, own); !strings.Contains(got, "+30k") || !strings.Contains(got, "estimate of estimates") {
		t.Fatalf("net = %q", got)
	}
	own[0].CacheReadTokens = 80000
	if got := ownContextNet("claude-code", deny, own); !strings.Contains(got, "-30k") {
		t.Fatalf("net = %q", got)
	}
	own[0].CacheReadTokens = 0
	if got := ownContextNet("claude-code", deny, own); got != "" {
		t.Fatalf("net without own tokens = %q", got)
	}
	if got := ownContextNet("codex", deny, own); got != "" {
		t.Fatalf("net for another harness = %q", got)
	}
}
