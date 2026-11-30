// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package failing is a fixture for scripts/bench-proof/head_to_head.py.
// TestBenchFixtureFails fails on purpose, so the benchmark can check that a
// compaction tool keeps the failure lines. Go skips testdata under ./... .
package failing

import "testing"

func TestBenchFixturePasses(t *testing.T) {
	if 2+2 != 4 {
		t.Fatal("arithmetic is broken")
	}
}

func TestBenchFixtureFails(t *testing.T) {
	got, want := 41, 42
	if got != want {
		t.Errorf("bench fixture: got %d, want %d", got, want)
	}
}
