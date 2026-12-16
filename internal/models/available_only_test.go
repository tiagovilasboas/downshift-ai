// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package models

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

// The user's only.<harness> filter narrows the detected list the same way
// routing does, and the listing names what it hid. The legacy harness key in
// the same file does not narrow a detected list.
func TestResolveAppliesTheOnlyFilter(t *testing.T) {
	dir := stateDir(t)
	b, _ := json.Marshal(map[string]any{"version": 1, "harnesses": map[string]any{
		"cursor": map[string]any{"source": "test", "fetched_at": time.Now(), "ordered": []string{"fast-1", "strong-1", "strong-2"}},
	}})
	write(t, dir, "discovered.json", string(b))
	write(t, dir, "session-models.json", `{"cursor":["fast-1"],"only":{"cursor":["strong-*"]}}`)
	l, err := Resolve("cursor", newFake(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range l.Models {
		ids = append(ids, m.ID)
	}
	if !reflect.DeepEqual(ids, []string{"strong-1", "strong-2"}) {
		t.Fatalf("models = %v, want the detected ids only.cursor keeps", ids)
	}
	if !reflect.DeepEqual(l.Only, []string{"strong-*"}) || !reflect.DeepEqual(l.OnlyHidden, []string{"fast-1"}) {
		t.Fatalf("only = %v, hidden = %v", l.Only, l.OnlyHidden)
	}
}

// Without an only key nothing is hidden.
func TestResolveWithoutOnlyHidesNothing(t *testing.T) {
	dir := stateDir(t)
	write(t, dir, "session-models.json", `{"cursor":["fast-1","strong-1"]}`)
	l, err := Resolve("cursor", newFake(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Models) != 2 || l.Only != nil || l.OnlyHidden != nil {
		t.Fatalf("listing = %+v", l)
	}
}
