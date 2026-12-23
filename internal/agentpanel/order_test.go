// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"fmt"
	"strings"
	"testing"
)

// No agent that was read disappears: not one whose parent is unknown, nor its
// children, nor a parent cycle; and depth follows the tree, not the log.
func TestOrderKeepsEveryAgent(t *testing.T) {
	in := []Agent{
		{ID: "a", Parent: "conv"}, {ID: "orphan", Parent: "ghost", Depth: 3}, {ID: "b", Parent: "a"},
		{ID: "o2", Parent: "orphan"}, {ID: "x", Parent: "y"}, {ID: "y", Parent: "x"}, {ID: "a", Parent: "conv"},
	}
	var got []string
	for _, a := range Order(in, "conv") {
		got = append(got, fmt.Sprint(a.ID, a.Depth))
	}
	if want := "a1 b2 orphan1 o22 x1 y2"; strings.Join(got, " ") != want {
		t.Errorf("order = %v, want %s", got, want)
	}
}
