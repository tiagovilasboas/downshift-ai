// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

import (
	"slices"
	"testing"
)

func TestASpawnStaysOnItsProvider(t *testing.T) {
	list := SessionList{Known: true, IDs: []string{"a/small", "b/small", "b/big", "bare"}}
	for name, tc := range map[string]struct {
		requested, current string
		want               []string
	}{
		"requested wins":     {"b/big", "a/small", []string{"b/small", "b/big"}},
		"inherits":           {"inherit", "a/small", []string{"a/small"}},
		"no provider prefix": {"bare", "", list.IDs},
		"unlisted provider":  {"c/big", "", []string{}},
	} {
		d := Decision{Baseline: Baseline{RequestedID: tc.requested, CurrentModel: Model{ID: tc.current}}}
		if got := sameProvider(d, list).IDs; !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
	if len(list.IDs) != 4 {
		t.Error("the session list was changed")
	}
}
