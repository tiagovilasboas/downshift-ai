// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package catalog

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

func versionTestCatalog() *Catalog {
	return build(catalogFile{Entries: []Entry{
		{ID: "gpt-5.6-luna", Family: "gpt-5.6-luna", Harness: "codex", Tier: "small"},
		{ID: "gpt-5.6-terra", Family: "gpt-5.6-terra", Harness: "codex", Tier: "mid"},
		{ID: "gpt-5.6-sol", Family: "gpt-5.6-sol", Harness: "codex", Tier: "mid"},
		{ID: "gpt-6.1-sol", Family: "gpt-6.1-sol", Harness: "codex", Tier: "frontier"},
		{ID: "gpt-6-astra", Family: "gpt-6-astra", Harness: "codex", Tier: "frontier", Routing: "explicit_only"},
		{ID: "gpt-reserve", Family: "gpt-reserve", Harness: "codex", Tier: "small"},
	}})
}

func TestLookupByID_NewVersionInheritsTier(t *testing.T) {
	c := versionTestCatalog()
	cases := []struct {
		id   string
		tier core.Tier
	}{
		{"gpt-6.1-terra", core.TierMid},      // only 5.6 Terra is listed
		{"gpt-6.2-sol", core.TierFrontier},   // newest Sol row wins over 5.6
		{"gpt-6.3-astra", core.TierFrontier}, // explicit_only line still has a tier
		{"openai/gpt-7-luna", core.TierSmall},
		{"GPT-6.2-SOL", core.TierFrontier},
		{"gpt-6.2-sol-low", core.TierFrontier}, // trailing effort suffix stripped
	}
	for _, tc := range cases {
		m, ok := c.LookupByID("codex", tc.id)
		if !ok {
			t.Errorf("LookupByID(%q) = not found, want tier %v", tc.id, tc.tier)
			continue
		}
		if m.Tier != tc.tier {
			t.Errorf("LookupByID(%q).Tier = %v, want %v", tc.id, m.Tier, tc.tier)
		}
		baseID, _ := stripVersionEffort(normaliseModelID(tc.id))
		if m.ID != baseID {
			t.Errorf("LookupByID(%q).ID = %q, want %q", tc.id, m.ID, baseID)
		}
	}
}

func TestLookupByID_VersionlessStaysUnknown(t *testing.T) {
	c := versionTestCatalog()
	for _, id := range []string{
		"gpt-6.2-nova",  // a line the catalog does not list
		"gpt-sol",       // no version segment
		"gpt-6.2",       // nothing but the vendor left
		"gpt-6-sol",     // other harness below
		"reserve-2-gpt", // different name order is a different line
	} {
		h := "codex"
		if id == "gpt-6-sol" {
			h = "claude-code"
		}
		if m, ok := c.LookupByID(h, id); ok {
			t.Errorf("LookupByID(%q, %q) = %q tier %v, want not found", h, id, m.ID, m.Tier)
		}
	}
}

func TestLookupByID_NewVersionIsNoAutomaticTarget(t *testing.T) {
	c := versionTestCatalog()
	if got := c.ModelFor("codex", core.TierFrontier); got.ID == "gpt-6.3-astra" || got.ID == "gpt-6-astra" {
		t.Errorf("ModelFor(frontier) = %q, an explicit_only line must never be an automatic target", got.ID)
	}
}

func TestLookupByID_OlderUnlistedVersionDoesNotInherit(t *testing.T) {
	c := versionTestCatalog()
	for _, id := range []string{
		"gpt-5.0-sol",        // older than both 5.6-sol (mid) and 6.1-sol (frontier)
		"gpt-5.5-sol",        // older than 5.6-sol and 6.1-sol
		"gpt-6.0-sol",        // older than 6.1-sol (newest row on the line)
		"gpt-5.5-terra",      // older than 5.6-terra (single row on the line)
		"gpt-5-luna",         // older than 5.6-luna
		"openai/gpt-5.0-sol", // provider prefix must not bypass version check
	} {
		if m, ok := c.LookupByID("codex", id); ok {
			t.Errorf("LookupByID(codex, %q) = %q tier %v, want not found (older version must not inherit)", id, m.ID, m.Tier)
		}
	}
	// A genuinely newer unlisted version on the same line still inherits.
	if m, ok := c.LookupByID("codex", "gpt-6.2-sol"); !ok || m.Tier != core.TierFrontier {
		t.Errorf("LookupByID(codex, gpt-6.2-sol) = %+v ok=%v, want frontier", m, ok)
	}
}

func TestIsExplicitOnly_VersionLineResolution(t *testing.T) {
	c := versionTestCatalog()
	cases := []struct {
		id   string
		want bool
	}{
		{"gpt-6-astra", true},                      // exact explicit_only id
		{"gpt-6.3-astra", true},                    // newer unlisted version of explicit_only line
		{"openai/gpt-6.3-astra", true},             // provider-prefixed newer unlisted version
		{"GPT-6.3-ASTRA", true},                    // case-insensitive newer unlisted version
		{"gpt-5.6-sol", false},                     // exact normal non-explicit id
		{"gpt-6.1-sol", false},                     // exact normal non-explicit id
		{"gpt-6.2-sol", false},                     // newer unlisted version of normal line
		{"openrouter/openai/gpt-6.3-astra", false}, // gateway slug stays separate
	}
	for _, tc := range cases {
		if got := c.IsExplicitOnly("codex", tc.id); got != tc.want {
			t.Errorf("IsExplicitOnly(codex, %q) = %v, want %v", tc.id, got, tc.want)
		}
	}
}

func TestSplitVersion(t *testing.T) {
	cases := []struct {
		id, base string
		n        int
	}{
		{"gpt-6.2-sol", "gpt-sol", 2},
		{"claude-haiku-4-5-20251001", "claude-haiku", 3},
		{"gpt-reserve", "gpt-reserve", 0},
	}
	for _, tc := range cases {
		base, v := splitVersion(tc.id)
		if base != tc.base || len(v) != tc.n {
			t.Errorf("splitVersion(%q) = %q %v, want %q with %d numbers", tc.id, base, v, tc.base, tc.n)
		}
	}
}
