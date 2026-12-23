// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
)

// No agent that was read disappears: not one whose parent could not be read,
// nor the members of a parent cycle.
func TestSpawnOrderKeepsEveryAgent(t *testing.T) {
	in := []agentpanel.Agent{
		{ID: "a", Parent: "conv"}, {ID: "b", Parent: "a"}, {ID: "orphan", Parent: "unread"},
		{ID: "x", Parent: "y"}, {ID: "y", Parent: "x"},
	}
	got := map[string]int{}
	for _, a := range spawnOrder(in, "conv") {
		got[a.ID]++
	}
	for _, id := range []string{"a", "b", "orphan", "x", "y"} {
		if got[id] != 1 {
			t.Errorf("%s shown %d times, want once", id, got[id])
		}
	}
}
