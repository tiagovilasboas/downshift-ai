// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"encoding/json"
	"testing"
)

// TestPruneGenericExpandOnlyJiraString: Jira's `expand` is a comma-separated
// string of expandable fields and goes; any other `expand` is data and stays.
func TestPruneGenericExpandOnlyJiraString(t *testing.T) {
	prune := func(src string) string {
		t.Helper()
		var v any
		if err := json.Unmarshal([]byte(src), &v); err != nil {
			t.Fatal(err)
		}
		out, _ := pruneGenericValue(v)
		b, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, c := range []struct{ name, in, want string }{
		{"jira string", `{"expand":"renderedFields,names","key":"X-1"}`, `{"key":"X-1"}`},
		{"jira string any case", `{"Expand":"schema","key":"X-1"}`, `{"key":"X-1"}`},
		{"bool", `{"items":[{"id":1,"expand":true,"children":[1]}]}`, `{"items":[{"children":[1],"expand":true,"id":1}]}`},
		{"number", `{"expand":2,"key":"X-1"}`, `{"expand":2,"key":"X-1"}`},
		{"object", `{"expand":{"depth":2},"key":"X-1"}`, `{"expand":{"depth":2},"key":"X-1"}`},
		{"array", `{"expand":["a","b"],"key":"X-1"}`, `{"expand":["a","b"],"key":"X-1"}`},
	} {
		if got := prune(c.in); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

// TestPruneGenericKeepsExpandBool runs the case from the review through the
// whole JSON pass: an `expand` flag on a tree node survives.
func TestPruneGenericKeepsExpandBool(t *testing.T) {
	var v any
	if err := json.Unmarshal([]byte(`{"items":[{"id":1,"expand":true,"children":[]}]}`), &v); err != nil {
		t.Fatal(err)
	}
	out, _ := pruneGenericValue(v)
	item := out.(map[string]any)["items"].([]any)[0].(map[string]any)
	if item["expand"] != true {
		t.Errorf("expand flag dropped: %v", item)
	}
}
