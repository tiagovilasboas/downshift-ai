// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"slices"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// The ids are the form `opencode models` prints; 9.9 is not in the catalog.
func TestOpenCodeCopilotModelsAreRankedPerProvider(t *testing.T) {
	var in []Model
	for _, id := range []string{
		"github-copilot/claude-opus-9.9", "github-copilot/claude-sonnet-9.9", "github-copilot/claude-haiku-9.9",
		"github-copilot/claude-haiku-4.5", "github-copilot/gpt-9.9-luna", "github-copilot/gpt-9.9-terra",
		"github-copilot/gpt-9.9-sol", "opencode/claude-haiku-9.10",
	} {
		in = append(in, Model{ID: id})
	}
	r := Order("opencode", in, catalog.Load())
	if len(r.Unranked) != 0 {
		t.Fatalf("without a tier: %v", r.Unranked)
	}
	if !slices.Equal(r.Superseded, []string{"github-copilot/claude-haiku-4.5"}) {
		t.Fatalf("superseded = %v, want only the older Copilot haiku", r.Superseded)
	}
	for id, tier := range map[string]core.Tier{
		"claude-haiku-9.9": core.TierSmall, "claude-sonnet-9.9": core.TierMid, "claude-opus-9.9": core.TierFrontier,
		"gpt-9.9-luna": core.TierSmall, "gpt-9.9-terra": core.TierMid, "gpt-9.9-sol": core.TierFrontier,
	} {
		m, ok := catalog.Load().LookupByID("opencode", "github-copilot/"+id)
		if !ok || m.Tier != tier {
			t.Errorf("%s tier = %v (%v), want %v", id, m.Tier, ok, tier)
		}
	}
	if !catalog.Load().IsExplicitOnly("opencode", "github-copilot/claude-fable-9.9") {
		t.Error("fable could be picked automatically")
	}
}
