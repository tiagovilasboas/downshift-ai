// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestBuildFlagsOverBudgetAndKeepsLargest(t *testing.T) {
	items := []Item{
		{Category: CatRules, Name: "a", Bytes: 400},
		{Category: CatRules, Name: "b", Bytes: 4000},
		{Category: CatRules, Name: "c", Bytes: 40},
		{Category: CatRules, Name: "d", Bytes: 4},
		{Category: CatSkills, Name: "s", Bytes: 40},
	}
	r := Build("h", items, map[Category]int64{CatRules: 1000, CatSkills: 1000})
	rules, skills := category(r, CatRules), category(r, CatSkills)
	if rules.Tokens != 1111 || !rules.Over || skills.Over {
		t.Fatalf("rules %d over=%v, skills over=%v; want 1111 over, skills under", rules.Tokens, rules.Over, skills.Over)
	}
	if len(rules.Largest) != LargestN || rules.Largest[0].Name != "b" || rules.Largest[0].Tokens != 1000 {
		t.Fatalf("largest = %+v", rules.Largest)
	}
	if r.OverCount != 1 || r.Items != 5 || r.Tokens != 1121 {
		t.Fatalf("totals = %+v", r)
	}
	if empty := category(Build("h", nil, nil), CatAgents); empty.Over || empty.Budget != DefaultBudgets[CatAgents] {
		t.Fatalf("empty category = %+v", empty)
	}
}

// The total budget adds every category; a category exactly on its own is not over.
func TestBuildTotalBudgetAndExactFit(t *testing.T) {
	budgets := map[Category]int64{CatInstructions: 1, CatRules: 10, CatSkills: 100, CatAgents: 1000, CatCommands: 10000}
	r := Build("h", []Item{{Category: CatRules, Name: "a", Bytes: 40}}, budgets)
	if r.Budget != 11111 {
		t.Fatalf("total budget = %d, want 11111", r.Budget)
	}
	if rules := category(r, CatRules); rules.Tokens != 10 || rules.Over || r.OverCount != 0 {
		t.Fatalf("rules = %+v, over count %d; %d tokens fit a budget of %d", rules, r.OverCount, rules.Tokens, rules.Budget)
	}
}

func TestReportJSONShape(t *testing.T) {
	r := Build("h", []Item{{Category: CatSkills, Name: "s", Path: "/p", Bytes: 8}}, nil)
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"harness", "estimate", "categories", "items", "est_tokens", "budget_tokens", "over_budget_categories"} {
		if _, ok := doc[k]; !ok {
			t.Fatalf("report JSON lacks %q: %s", k, b)
		}
	}
	cats := doc["categories"].([]any)
	if len(cats) != len(Categories) {
		t.Fatalf("categories = %d, want %d", len(cats), len(Categories))
	}
	var keys []string
	for k := range cats[0].(map[string]any) {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"budget_tokens", "bytes", "category", "count", "est_tokens", "largest", "over_budget"}
	if !slices.Equal(keys, want) {
		t.Fatalf("category keys = %v, want %v", keys, want)
	}
	if _, ok := cats[0].(map[string]any)["largest"].([]any); !ok {
		t.Fatal("largest must be an array, never null")
	}
}
