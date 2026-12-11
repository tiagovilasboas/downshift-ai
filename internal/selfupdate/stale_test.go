// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package selfupdate

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRemoveStaleSiblings(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		file string
		age  time.Duration
		gone bool
	}{
		{"interrupted update removed", ".downshift-update-123", 2 * time.Hour, true},
		{"update in flight kept", ".downshift-update-456", time.Minute, false},
		{"other file kept", "other-tool", 48 * time.Hour, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, tc.file)
			if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
			at := now.Add(-tc.age)
			if err := os.Chtimes(p, at, at); err != nil {
				t.Fatal(err)
			}
			removeStaleSiblings(filepath.Join(dir, "downshift"), now)
			if _, err := os.Stat(p); os.IsNotExist(err) != tc.gone {
				t.Fatalf("gone=%v, want %v", os.IsNotExist(err), tc.gone)
			}
		})
	}
}
