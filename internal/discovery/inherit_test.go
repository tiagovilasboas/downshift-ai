// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"reflect"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
)

// listedCat is fakeCat with the optional Entries capability line inheritance
// reads; plain fakeCat keeps the older tests on successor-only behaviour.
type listedCat struct{ fakeCat }

func (l listedCat) Entries() []catalog.Entry { return l.entries }

var codexCat = listedCat{fakeCat{entries: []catalog.Entry{
	{ID: "gpt-6-luna", Family: "gpt-6-luna", Harness: "codex", Tier: "small"},
	{ID: "gpt-5.6-terra", Family: "gpt-5.6-terra", Harness: "codex", Tier: "mid"},
	{ID: "gpt-6-sol", Family: "gpt-6-sol", Harness: "codex", Tier: "frontier"},
	{ID: "gpt-6.1-sol", Family: "gpt-6.1-sol", Harness: "codex", Tier: "frontier"},
	{ID: "gpt-6-astra", Family: "gpt-6-astra", Harness: "codex", Tier: "frontier", Routing: "explicit_only"},
}}}

func metaTier(r Ranked, id string) string {
	for _, m := range r.Metadata {
		if m.ID == id {
			return m.Tier
		}
	}
	return "absent"
}

func TestInheritFromDeclaredSuccessor(t *testing.T) {
	r := Order("codex", []Model{{ID: "gpt-6.1-terra", Replaces: []string{"gpt-5.6-terra"}}}, codexCat)
	if !reflect.DeepEqual(r.IDs, []string{"gpt-6.1-terra"}) {
		t.Fatalf("ordered = %v", r.IDs)
	}
	want := []Inheritance{{ID: "gpt-6.1-terra", From: "gpt-5.6-terra", Via: viaSuccessor}}
	if !reflect.DeepEqual(r.Inherited, want) {
		t.Errorf("inherited = %+v", r.Inherited)
	}
	if got := metaTier(r, "gpt-6.1-terra"); got != "mid" {
		t.Errorf("metadata tier = %q, want mid: the hook reads the tier from here", got)
	}
}

func TestInheritNewerVersionOfALineAndSupersedeTheOlder(t *testing.T) {
	r := Order("codex", []Model{{ID: "gpt-6-luna"}, {ID: "gpt-6-sol"}, {ID: "gpt-6.1-sol"}, {ID: "gpt-6.2-sol"}}, codexCat)
	if want := []string{"gpt-6-luna", "gpt-6.2-sol"}; !reflect.DeepEqual(r.IDs, want) {
		t.Fatalf("ordered = %v, want %v", r.IDs, want)
	}
	if want := []string{"gpt-6-sol", "gpt-6.1-sol"}; !reflect.DeepEqual(r.Superseded, want) {
		t.Errorf("superseded = %v, want %v", r.Superseded, want)
	}
	want := []Inheritance{{ID: "gpt-6.2-sol", From: "gpt-6.1-sol", Via: viaLine}}
	if !reflect.DeepEqual(r.Inherited, want) {
		t.Errorf("inherited = %+v", r.Inherited)
	}
	if got := metaTier(r, "gpt-6.2-sol"); got != "frontier" {
		t.Errorf("metadata tier = %q", got)
	}
	if got := metaTier(r, "gpt-6.1-sol"); got != "" {
		t.Errorf("a catalog model's metadata tier = %q, want empty (the catalog answers)", got)
	}
}

func TestNoInheritance(t *testing.T) {
	cases := []struct {
		name string
		cat  Catalog
		m    Model
	}{
		{"older version of a line", codexCat, Model{ID: "gpt-6.0.9-sol"}},
		{"line of an explicit-only row", codexCat, Model{ID: "gpt-6.3-astra"}},
		{"successor of an explicit-only row", codexCat, Model{ID: "gpt-7-nova", Replaces: []string{"gpt-6-astra"}}},
		{"successor of an unknown id", codexCat, Model{ID: "gpt-7-nova", Replaces: []string{"gpt-1"}}},
		{"no line in the catalog", codexCat, Model{ID: "grok-4.6"}},
		{"other harness's line", codexCat, Model{ID: "gpt-6.2-sol"}},
		{"catalog without Entries", codexCat.fakeCat, Model{ID: "gpt-6.2-sol"}},
		{"provider tier wins", codexCat, Model{ID: "gpt-6.2-sol", Tier: "bogus"}},
		{"gateway id", codexCat, Model{ID: "gpt-6.2-sol", Gateway: true}},
		{"openrouter prefix", codexCat, Model{ID: "openrouter/gpt-6.2-sol"}},
		{"9router prefix", codexCat, Model{ID: "9router/gpt-6.2-sol"}},
		{"id without a version", codexCat, Model{ID: "gpt-sol"}},
	}
	for _, c := range cases {
		harness := "codex"
		if c.name == "other harness's line" {
			harness = "cursor"
		}
		r := Order(harness, []Model{c.m}, c.cat)
		if len(r.IDs) != 0 || len(r.Inherited) != 0 {
			t.Errorf("%s: ordered %v, inherited %+v; want nothing routed", c.name, r.IDs, r.Inherited)
		}
	}
}

// Aliases of one family (Cursor's effort ids) stay one group: the line comes
// from the catalog family, not from each alias.
func TestAliasesOfOneFamilyStayOneGroup(t *testing.T) {
	cat := listedCat{fakeCat{entries: []catalog.Entry{
		{ID: "gpt-5.6-sol-high", Family: "gpt-5.6-sol", Aliases: []string{"gpt-5.6-sol-medium"}, Harness: "cursor", Tier: "frontier", Effort: "medium"},
	}}}
	r := Order("cursor", []Model{{ID: "gpt-5.6-sol-high"}, {ID: "gpt-5.6-sol-medium"}}, cat)
	if len(r.IDs) != 1 {
		t.Fatalf("ordered = %v, want one id for one family", r.IDs)
	}
}

func TestLineOf(t *testing.T) {
	for id, want := range map[string]string{
		"gpt-6.2-sol":               "gpt-#-sol",
		"gpt-6-sol":                 "gpt-#-sol",
		"claude-haiku-4-5-20251001": "claude-haiku-#",
		"Claude-Sonnet-5-5":         "claude-sonnet-#",
		"gpt-sol":                   "",
	} {
		if got := lineOf(id); got != want {
			t.Errorf("lineOf(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestParseCodexCacheReadsUpgradeFromHiddenEntries(t *testing.T) {
	ms, err := parseCodexCache([]byte(`{"models":[
	 {"slug":"gpt-6.1-terra","visibility":"list"},
	 {"slug":"gpt-5.6-terra","visibility":"hide","upgrade":{"model":"gpt-6.1-terra"}},
	 {"slug":"gpt-6-luna","visibility":"list","upgrade":null},
	 {"slug":"loop","visibility":"hide","upgrade":{"model":"loop"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 || !reflect.DeepEqual(ms[0].Replaces, []string{"gpt-5.6-terra"}) || ms[1].Replaces != nil {
		t.Fatalf("got %+v", ms)
	}
}

// The embedded catalog with Codex's real cache shape: the newest model of each
// line is routed, whatever version the catalog stops at.
func TestEmbeddedCatalogRoutesNewestCodexModels(t *testing.T) {
	ms, err := parseCodexCache([]byte(`{"models":[
	 {"slug":"gpt-6.2-sol","visibility":"list"},
	 {"slug":"gpt-6.1-terra","visibility":"list"},
	 {"slug":"gpt-6.1-sol","visibility":"list"},
	 {"slug":"gpt-6-sol","visibility":"list"},
	 {"slug":"gpt-6-luna","visibility":"list"},
	 {"slug":"gpt-5.6-sol","visibility":"hide","upgrade":{"model":"gpt-6.2-sol"}},
	 {"slug":"gpt-5.6-terra","visibility":"hide","upgrade":{"model":"gpt-6.1-terra"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	r := Order("codex", ms, catalog.Load())
	for _, id := range []string{"gpt-6.2-sol", "gpt-6.1-terra", "gpt-6-luna"} {
		if !contains(r.IDs, id) {
			t.Errorf("%s not routed: ordered %v, unranked %v", id, r.IDs, r.Unranked)
		}
	}
	for _, id := range []string{"gpt-6-sol", "gpt-6.1-sol"} {
		if contains(r.IDs, id) {
			t.Errorf("%s routed though a newer model of its line is offered: %v", id, r.IDs)
		}
	}
}

func TestGroupKeyIncludesProviderWithoutFamily(t *testing.T) {
	e := catalog.Entry{ID: "model-x", Tier: "mid"}
	a := groupKey(Model{ID: "prov-a/model-x"}, e)
	b := groupKey(Model{ID: "prov-b/model-x"}, e)
	if a == b || a != "id:prov-a/model-x" || b != "id:prov-b/model-x" {
		t.Fatalf("group keys = %q vs %q, want distinct provider-qualified keys", a, b)
	}
	if got := groupKey(Model{ID: "model-x"}, e); got != "id:model-x" {
		t.Fatalf("unqualified group key = %q, want id:model-x", got)
	}
}
