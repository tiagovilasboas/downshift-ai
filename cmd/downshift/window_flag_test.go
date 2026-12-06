// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

func TestParseSinceDays(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"24h", 1, false},
		{"12h", 1, false},
		{"1h", 1, false},
		{"90m", 1, false},
		{"25h", 2, false},
		{"7d", 7, false},
		{"2w", 14, false},
		{"", 0, true},
		{"0", 0, true},
		{"0d", 0, true},
		{"-1d", 0, true},
		{"0w", 0, true},
		{"-2w", 0, true},
		{"0h", 0, true},
		{"-5h", 0, true},
		{"abc", 0, true},
		{"7x", 0, true},
		{"d", 0, true},
		{"w", 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := parseSinceDays(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("parseSinceDays(%q) err = %v, wantErr %v", tc.in, err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("parseSinceDays(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestReportSinceAndMutualExclusion(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantRC  int
		wantSub string
	}{
		{"since 24h", []string{"--since=24h", "--text"}, 0, "last 1 days"},
		{"since 7d", []string{"--since=7d", "--text"}, 0, "last 7 days"},
		{"since 2w", []string{"--since=2w", "--text"}, 0, "last 14 days"},
		{"daily since 5d", []string{"--daily", "--since=5d"}, 0, "last 5 days"},
		{"history with since", []string{"--history", "--since=7d"}, 2, "--history"},
		{"days and since", []string{"--days=7", "--since=7d"}, 2, "cannot be combined"},
		{"since zero", []string{"--since=0d"}, 2, "invalid --since"},
		{"since negative", []string{"--since=-2d"}, 2, "invalid --since"},
		{"since malformed", []string{"--since=bogus"}, 2, "invalid --since"},
		{"since empty", []string{"--since="}, 2, "invalid --since"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			periodsState(t)
			var out, errOut bytes.Buffer
			rc := runReport(tc.args, &out, &errOut)
			if rc != tc.wantRC {
				t.Fatalf("runReport(%v) = %d, want %d (stderr=%q)", tc.args, rc, tc.wantRC, errOut.String())
			}
			combined := out.String() + errOut.String()
			if tc.wantSub != "" && !strings.Contains(combined, tc.wantSub) {
				t.Errorf("output missing %q:\n%s", tc.wantSub, combined)
			}
		})
	}
}

func TestStatsSinceAndMutualExclusion(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantRC  int
		wantSub string
	}{
		{"since 24h", []string{"--since=24h"}, 0, "last 1 days"},
		{"since 7d", []string{"--since=7d"}, 0, "last 7 days"},
		{"since 2w", []string{"--since=2w"}, 0, "last 14 days"},
		{"days and since", []string{"--days=7", "--since=7d"}, 2, ""},
		{"since zero", []string{"--since=0d"}, 2, ""},
		{"since negative", []string{"--since=-1w"}, 2, ""},
		{"since malformed", []string{"--since=nope"}, 2, ""},
		{"since empty", []string{"--since="}, 2, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			endEnv(t)
			path, err := execwrap.EventsPath()
			if err != nil {
				t.Fatal(err)
			}
			ev := execwrap.Event{TS: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339), RawBytes: 4100, EmittedBytes: 100, Compacted: true}
			if err := execwrap.Append(path, ev); err != nil {
				t.Fatal(err)
			}
			var rc int
			out := captureStdout(func() { rc = runStats(tc.args) })
			if rc != tc.wantRC {
				t.Fatalf("runStats(%v) = %d, want %d (out=%q)", tc.args, rc, tc.wantRC, out)
			}
			if tc.wantSub != "" && !strings.Contains(out, tc.wantSub) {
				t.Errorf("stdout missing %q:\n%s", tc.wantSub, out)
			}
		})
	}
}

func TestDiscoverDaysAndMutualExclusion(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantRC  int
		wantSub string
	}{
		{"days=7", []string{"--days=7", "--json"}, 0, `"since": "7d"`},
		{"days 3", []string{"--days", "3"}, 0, "last 3d"},
		{"since 2w", []string{"--since=2w", "--json"}, 0, `"since": "2w"`},
		{"days and since", []string{"--days=7", "--since=7d"}, 2, "cannot be combined"},
		{"days zero", []string{"--days=0"}, 2, "invalid --days"},
		{"days negative", []string{"--days=-3"}, 2, "invalid --days"},
		{"since zero", []string{"--since=0d"}, 2, "bad --since"},
		{"since malformed", []string{"--since=bad"}, 2, "bad --since"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testenv.SetHome(t, t.TempDir())
			// Ensure .claude exists or not — Scan handles missing roots cleanly.
			_ = os.MkdirAll(filepath.Join(os.Getenv("HOME"), ".claude"), 0o755)
			var out, errOut bytes.Buffer
			rc := runDiscover(tc.args, &out, &errOut)
			if rc != tc.wantRC {
				t.Fatalf("runDiscover(%v) = %d, want %d (stderr=%q)", tc.args, rc, tc.wantRC, errOut.String())
			}
			combined := out.String() + errOut.String()
			if tc.wantSub != "" && !strings.Contains(combined, tc.wantSub) {
				t.Errorf("output missing %q:\n%s", tc.wantSub, combined)
			}
		})
	}
}
