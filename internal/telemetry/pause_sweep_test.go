// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package telemetry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func TestSweepPauseMarkers(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	hash := func(c string) string { return strings.Repeat(c, 64) }
	cases := []struct {
		name string
		file string
		age  time.Duration
		gone bool
	}{
		{"active pause kept", hash("a"), time.Hour, false},
		{"expired pause removed", hash("b"), PauseTTL + time.Minute, true},
		{"foreign name kept", "notes", 48 * time.Hour, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(paths.EnvStateDir, t.TempDir())
			dir, _ := paths.Join("paused")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(dir, tc.file)
			if err := os.WriteFile(p, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			at := now.Add(-tc.age)
			if err := os.Chtimes(p, at, at); err != nil {
				t.Fatal(err)
			}
			SweepPauseMarkers(now)
			if _, err := os.Stat(p); os.IsNotExist(err) != tc.gone {
				t.Fatalf("gone=%v, want %v", os.IsNotExist(err), tc.gone)
			}
		})
	}
}
