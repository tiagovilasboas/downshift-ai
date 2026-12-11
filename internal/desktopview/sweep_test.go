// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package desktopview

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreSweep(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	big := make([]byte, 8<<20)
	cases := []struct {
		name string
		size int
		age  time.Duration
		file string
		gone bool
	}{
		{"fresh view kept", 10, time.Minute, "a.view", false},
		{"view past TTL removed", 10, 11 * time.Minute, "b.view", true},
		{"fresh temp kept", 10, time.Minute, ".put-1.tmp", false},
		{"stale temp removed", 10, 2 * time.Hour, ".put-2.tmp", true},
		{"other name kept", 10, 48 * time.Hour, "notes.txt", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := Store{Dir: t.TempDir(), TTL: DefaultTTL, Now: func() time.Time { return now }}
			p := filepath.Join(s.Dir, tc.file)
			writeAged(t, p, big[:tc.size], now.Add(-tc.age))
			s.Sweep()
			if _, err := os.Stat(p); os.IsNotExist(err) != tc.gone {
				t.Fatalf("gone=%v, want %v", os.IsNotExist(err), tc.gone)
			}
		})
	}
	t.Run("total cap drops oldest", func(t *testing.T) {
		s := Store{Dir: t.TempDir(), TTL: DefaultTTL, Now: func() time.Time { return now }}
		for i, name := range []string{"1.view", "2.view", "3.view"} {
			writeAged(t, filepath.Join(s.Dir, name), big, now.Add(-time.Duration(3-i)*time.Minute))
		}
		s.Sweep()
		if _, err := os.Stat(filepath.Join(s.Dir, "1.view")); !os.IsNotExist(err) {
			t.Fatal("oldest view kept over the cap")
		}
		for _, name := range []string{"2.view", "3.view"} {
			if _, err := os.Stat(filepath.Join(s.Dir, name)); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
	})
}

func writeAged(t *testing.T, p string, data []byte, at time.Time) {
	t.Helper()
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}
}
