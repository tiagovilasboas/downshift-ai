// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package catalog

import "testing"

func TestOpenCodeGeminiCatalogEntries(t *testing.T) {
	c, err := parse(embeddedJSON)
	if err != nil {
		t.Fatalf("parse embedded catalog: %v", err)
	}
	cases := []struct {
		id       string
		wantTier string
	}{
		{"gemini-helium", "mid"},
		{"github-copilot/gemini-helium", "mid"},
		{"gemini-4-neon", "frontier"},
		{"github-copilot/gemini-4-neon", "frontier"},
	}
	for _, tc := range cases {
		e, ok := c.EntryFor("opencode", tc.id)
		if !ok {
			t.Fatalf("EntryFor(opencode, %q) not found", tc.id)
		}
		if e.Tier != tc.wantTier || e.Provider != "google" || e.NativeName != "" {
			t.Errorf("EntryFor(opencode, %q) = (tier=%q, provider=%q, native=%q), want (tier=%q, provider=\"google\", native=\"\")",
				tc.id, e.Tier, e.Provider, e.NativeName, tc.wantTier)
		}
	}
}
