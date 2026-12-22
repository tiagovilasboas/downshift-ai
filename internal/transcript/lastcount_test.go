// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package transcript

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestLastCount(t *testing.T) {
	pick := func(line []byte) (int64, bool) {
		n, err := strconv.ParseInt(strings.TrimSpace(string(line)), 10, 64)
		return n, err == nil
	}
	long := strings.Repeat("x", CountTailBytes)
	for name, tc := range map[string]struct {
		body string
		want int64
	}{
		"last reading":                {"5\n9\n7\nother\n", 7},
		"no newline at the end":       {"5\n7", 7},
		"zero clears":                 {"5\n0\nother\n", 0},
		"a reading after the zero":    {"5\n0\n3\n", 3},
		"negative is no reading":      {"5\n-9\n", 5},
		"implausible is no reading":   {"5\n9223372036854775807\n", 5},
		"across blocks":               {"5\n" + long[:3*lastCountChunk] + "\nother\n", 5},
		"none":                        {"other\n", 0},
		"before the tail":             {"5\n" + long + "\n", 0},
		"partial first line is no 78": {"5678\n" + long[:CountTailBytes-3] + "\n", 0},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "s.jsonl")
			if err := os.WriteFile(path, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			if got, ok := LastCount(path, pick); got != tc.want || ok != (tc.want > 0) {
				t.Fatalf("got %d ok=%v, want %d", got, ok, tc.want)
			}
		})
	}
	if _, ok := LastCount(filepath.Join(t.TempDir(), "none.jsonl"), pick); ok {
		t.Fatal("a missing file has no count")
	}
}

// Reading stops at the latest reading: a dense tail costs one decode, not one
// per row.
func TestLastCountStopsAtTheLatestReading(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(path, []byte(strings.Repeat("7\n", CountTailBytes/2)), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	got, ok := LastCount(path, func(line []byte) (int64, bool) { calls++; return 7, len(line) > 0 })
	if got != 7 || !ok || calls > 2 {
		t.Fatalf("got %d ok=%v after %d lines, want 7 after the newest", got, ok, calls)
	}
}
