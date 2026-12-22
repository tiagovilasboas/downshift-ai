// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package decide

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/routing/contract"
	"github.com/tiagovilasboas/downshift-ai/internal/routing/policy"
)

// The agent's declared tier applies only to an inherited model, only downward,
// and routing.agent_default_tier: false turns it off.
func TestDecideAgentDefault(t *testing.T) {
	on, off := testPolicy(), testPolicy()
	on.AgentDefault, off.AgentDefault = true, false
	build := func(pol *policy.Policy, inherited bool, tier contract.Tier) Input {
		return Input{
			Request: req(func(r *contract.Request) { r.ModelInherited = inherited }),
			Policy:  pol, Now: now, Catalog: newCatalog(), AgentDefaultTier: tier,
		}
	}
	cases := []struct {
		name    string
		in      Input
		verdict contract.Verdict
	}{
		{"inherited + small default moves down", build(on, true, contract.TierSmall), contract.VerdictAgentDefault},
		{"inherited + mid default moves down", build(on, true, contract.TierMid), contract.VerdictAgentDefault},
		{"default equal to inherited keeps", build(on, true, contract.TierFrontier), contract.VerdictKept},
		{"named model wins", build(on, false, contract.TierSmall), contract.VerdictKept},
		{"policy switch off keeps", build(off, true, contract.TierSmall), contract.VerdictKept},
		{"no declared tier keeps", build(on, true, contract.TierUnknown), contract.VerdictKept},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, n := Decide(c.in)
			if n.Verdict != c.verdict {
				t.Fatalf("verdict = %q, want %q", n.Verdict, c.verdict)
			}
		})
	}
}

func TestDecideAgentTypeHint(t *testing.T) {
	t.Run("fallback applies and emits AgentTypeHint", func(t *testing.T) {
		in := Input{
			Request:       req(func(r *contract.Request) { r.ModelInherited = true }),
			Policy:        testPolicy(),
			Now:           now,
			Catalog:       newCatalog(),
			AgentTypeHint: contract.TierSmall,
		}
		d, n := Decide(in)
		if n.Verdict != contract.VerdictDefault || n.TierTo != contract.TierSmall {
			t.Fatalf("verdict/tier = %q/%q, want default/small", n.Verdict, n.TierTo)
		}
		if !d.Guards.AgentTypeHint || d.Guards.AgentDefaultTier {
			t.Fatalf("guards = %+v, want AgentTypeHint=true AgentDefaultTier=false", d.Guards)
		}
	})

	t.Run("explicit tier hint beats AgentTypeHint", func(t *testing.T) {
		in := Input{
			Request: req(func(r *contract.Request) {
				r.ModelInherited = true
				r.Hint.Tier = contract.TierMid
			}),
			Policy:        testPolicy(),
			Now:           now,
			Catalog:       newCatalog(),
			AgentTypeHint: contract.TierSmall,
		}
		d, n := Decide(in)
		if n.Verdict != contract.VerdictHintDown || n.TierTo != contract.TierMid {
			t.Fatalf("verdict/tier = %q/%q, want hint_down/mid", n.Verdict, n.TierTo)
		}
		if d.Guards.AgentTypeHint || d.Guards.AgentDefaultTier {
			t.Fatalf("guards = %+v, want both false", d.Guards)
		}
	})

	t.Run("AgentTypeHint does not trigger AboveAgentDefault", func(t *testing.T) {
		in := Input{
			Request:       req(func(r *contract.Request) { r.ModelInherited = false }),
			Policy:        testPolicy(),
			Now:           now,
			Catalog:       newCatalog(),
			AgentTypeHint: contract.TierSmall,
			AgentName:     "research",
		}
		d, _ := Decide(in)
		if d.Guards.AboveAgentDefault {
			t.Fatalf("AboveAgentDefault = true, want false for AgentTypeHint")
		}
	})
}
