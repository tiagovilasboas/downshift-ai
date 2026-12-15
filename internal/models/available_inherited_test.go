// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package models

import (
	"encoding/json"
	"testing"
	"time"
)

// A model the catalog lacks takes its tier from the discovery metadata and says
// which model it inherited it from; a model with its own tier says nothing.
func TestResolveShowsAnInheritedTier(t *testing.T) {
	dir := stateDir(t)
	b, _ := json.Marshal(map[string]any{"version": 1, "harnesses": map[string]any{
		"cursor": map[string]any{
			"source": "test", "fetched_at": time.Now(), "ordered": []string{"fast-1", "strong-2"},
			"model_metadata": []map[string]any{{"id": "strong-2", "tier": "frontier", "harness": "cursor"}},
			"inherited":      []map[string]any{{"id": "strong-2", "from": "strong-1", "via": "line"}, {"id": "gone-3", "from": "strong-1", "via": "line"}},
		},
	}})
	write(t, dir, "discovered.json", string(b))
	l, err := Resolve("cursor", newFake(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := byID(l)
	if len(l.Models) != 2 {
		t.Fatalf("models = %+v; an inheritance record never adds an id", l.Models)
	}
	if m := got["strong-2"]; m.Tier != "frontier" || m.Untiered || m.InheritedFrom != "strong-1" || m.InheritedVia != "line" {
		t.Errorf("strong-2 = %+v", m)
	}
	if m := got["fast-1"]; m.InheritedFrom != "" || m.InheritedVia != "" {
		t.Errorf("fast-1 has its own tier: %+v", m)
	}
}
