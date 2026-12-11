// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
)

// A harness whose only figure is a negative net (added context with no cut,
// e.g. the unknown direct/MCP rows) keeps its row so the table adds up.
func TestPaneRowKeepsNegativeOnlyUnknown(t *testing.T) {
	var n accounting.Numbers
	n.Compactor.Tokens = -15312
	s, ok := paneRowOf(accounting.UnknownHarness, n)
	if !ok {
		t.Fatal("unknown row with a negative net was dropped")
	}
	if got := paneCells(s)[0]; got != "unknown (direct/MCP)" {
		t.Fatalf("label = %q", got)
	}
	if _, ok := paneRowOf("codex", accounting.Numbers{}); ok {
		t.Fatal("an empty harness must stay hidden")
	}
}
