// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A stamp touched in the last day by an older or unversioned binary is a live
// MCP server of an older build: doctor warns once with the restart fix. Same
// version, newer version, idle stamps and a dev build give no row.
func TestCheckMCPServerVersions(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	stamp := func(t *testing.T, dir, session, version string, age time.Duration) {
		t.Helper()
		if err := writeMCPStampV(dir, "claude-code", session, 897, version, now.Add(-age)); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(filepath.Join(dir, "claude-code."+session), now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name    string
		current string
		stamps  map[string]struct {
			version string
			age     time.Duration
		}
		wantWarn bool
		wantIn   []string
	}{
		{"older and unversioned in use", "0.33.8", map[string]struct {
			version string
			age     time.Duration
		}{"a": {"0.33.5", time.Hour}, "b": {"", 2 * time.Hour}, "c": {"0.33.8", time.Hour}}, true,
			[]string{"2 MCP servers", "0.33.5", "unversioned", "this binary is 0.33.8"}},
		{"all current", "0.33.8", map[string]struct {
			version string
			age     time.Duration
		}{"a": {"0.33.8", time.Hour}, "b": {"0.34.0", time.Hour}}, false, nil},
		{"older but idle for days", "0.33.8", map[string]struct {
			version string
			age     time.Duration
		}{"a": {"0.33.5", 4 * 24 * time.Hour}}, false, nil},
		{"dev build: no verdict", "", map[string]struct {
			version string
			age     time.Duration
		}{"a": {"", time.Hour}}, false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), mcpStampDirName)
			for s, v := range c.stamps {
				stamp(t, dir, s, v.version, v.age)
			}
			rep := &doctorReport{}
			checkMCPServerVersionsIn(rep, doctorEnv{Now: func() time.Time { return now }}, dir, c.current)
			if !c.wantWarn {
				if len(rep.Checks) != 0 {
					t.Fatalf("want no row, got %+v", rep.Checks)
				}
				return
			}
			if len(rep.Checks) != 1 || rep.Checks[0].Status != doctorWarn || rep.Warnings != 1 {
				t.Fatalf("want one warn, got %+v", rep.Checks)
			}
			got := rep.Checks[0]
			for _, s := range c.wantIn {
				if !strings.Contains(got.Detail, s) {
					t.Errorf("detail %q lacks %q", got.Detail, s)
				}
			}
			if got.Fix != "restart the harness sessions so their MCP servers run the new binary" {
				t.Errorf("fix = %q", got.Fix)
			}
		})
	}
}

// The versioned stamp keeps every reader of the size working, and a stamp
// never holds text that is not a version.
func TestMCPStampVersionRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), mcpStampDirName)
	now := time.Now()
	if err := writeMCPStampV(dir, "claude-code", "a", 897, "0.33.8", now); err != nil {
		t.Fatal(err)
	}
	if err := writeMCPStampV(dir, "claude-code", "b", 500, "not a version; rm -rf", now); err != nil {
		t.Fatal(err)
	}
	if n, v := readStamp(filepath.Join(dir, "claude-code.a")); n != 897 || v != "0.33.8" {
		t.Errorf("a = %d %q", n, v)
	}
	if n, v := readStamp(filepath.Join(dir, "claude-code.b")); n != 500 || v != "" {
		t.Errorf("b = %d %q, want the size and no version", n, v)
	}
	if got := maxMCPStamp(dir, "claude-code"); got != 897 {
		t.Errorf("maxMCPStamp = %d, want 897", got)
	}
	if got := readMCPStamp(dir, "claude-code", "a"); got != 897 {
		t.Errorf("readMCPStamp = %d, want 897", got)
	}
}
