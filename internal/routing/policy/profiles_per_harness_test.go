// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package policy

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/routing/contract"
)

// One profile name may serve several harnesses: `policy init` writes an
// `explore` profile for each harness it has a list for. Refusing that file
// made the whole policy invalid, and doubt then kept every spawn unrouted.
func TestOneProfileNameServesEveryHarness(t *testing.T) {
	p, err := Load(Locations{Project: projectFile(t, wrap(`{"profiles":[
		{"name":"explore","tier":"small","harness":"claude-code"},
		{"name":"explore","tier":"mid","harness":"opencode"}]}`))})
	if err != nil {
		t.Fatalf("one name for two harnesses refused: %v", err)
	}
	for harness, tier := range map[contract.HarnessID]contract.Tier{"claude-code": contract.TierSmall, "opencode": contract.TierMid} {
		got, ok := p.ProfileFor("explore", harness)
		if !ok || got.Tier != tier {
			t.Errorf("ProfileFor(explore, %s) = %+v, %v; want tier %s", harness, got, ok, tier)
		}
	}
	if _, ok := p.ProfileFor("explore", "codex"); ok {
		t.Error("ProfileFor found a profile for a harness that declares none")
	}
}

// The project replaces the user's profile of the same name only for the same
// harness; the user's profile of that name for another harness stays.
func TestProjectProfileReplacesOnlyItsHarness(t *testing.T) {
	p, err := Load(Locations{
		Project: projectFile(t, wrap(`{"profiles":[{"name":"explore","tier":"mid","harness":"codex"}]}`)),
		User: userFile(t, wrap(`{"profiles":[
			{"name":"explore","tier":"small","harness":"codex"},
			{"name":"explore","tier":"small","harness":"cursor"}]}`)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := p.ProfileFor("explore", "codex"); got.Tier != contract.TierMid {
		t.Errorf("codex explore = %s, want the project's mid", got.Tier)
	}
	if got, ok := p.ProfileFor("explore", "cursor"); !ok || got.Tier != contract.TierSmall {
		t.Errorf("cursor explore = %+v, %v; want the user's small", got, ok)
	}
	if len(p.Profiles) != 2 {
		t.Errorf("profiles = %d, want 2", len(p.Profiles))
	}
}

// A fallback is looked up in the profile's own harness first.
func TestFallbackResolvesInItsHarness(t *testing.T) {
	_, err := Load(Locations{Project: projectFile(t, wrap(`{"profiles":[
		{"name":"cheap","tier":"frontier","harness":"cursor"},
		{"name":"cheap","tier":"small","harness":"codex"},
		{"name":"work","tier":"mid","harness":"codex","fallback":"cheap"}]}`))})
	if err != nil {
		t.Fatalf("fallback to the same harness's lower profile refused: %v", err)
	}
}
