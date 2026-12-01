// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package decide

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/routing/contract"
	"github.com/tiagovilasboas/downshift-ai/internal/routing/policy"
)

// A profile name declared for several harnesses resolves to the spawn's own
// harness, even when another harness's entry comes first.
func TestAgentTypeProfileUsesTheSpawnHarness(t *testing.T) {
	pol := &policy.Policy{Profiles: []policy.Profile{
		{Name: "explore", Tier: contract.TierSmall, Harness: "other"},
		{Name: "explore", Tier: contract.TierMid, Harness: h},
	}}
	d, n := Decide(Input{Request: req(func(r *contract.Request) { r.AgentType = "Explore" }), Policy: pol, Now: now, Catalog: newCatalog()})
	if n.Verdict != contract.VerdictProfile || n.Profile != "explore" || n.TierTo != contract.TierMid || d.Model.ID != "mid-model" {
		t.Fatalf("got verdict %s profile %q tier %s model %q; want this harness's explore on mid-model", n.Verdict, n.Profile, n.TierTo, d.Model.ID)
	}
}
