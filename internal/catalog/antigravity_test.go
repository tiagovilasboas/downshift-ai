// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package catalog

import (
	"reflect"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

func TestAntigravityCatalogModelsAndNativeNames(t *testing.T) {
	c, err := parse(embeddedJSON)
	if err != nil {
		t.Fatalf("parse embedded catalog: %v", err)
	}

	cases := []struct {
		id           string
		wantID       string
		wantTier     core.Tier
		wantNative   string
		wantExplicit bool
		checkEfforts bool
		wantEfforts  []string
	}{
		{
			id:         "flash_lite",
			wantID:     "flash_lite",
			wantTier:   core.TierSmall,
			wantNative: "flash_lite",
		},
		{
			id:         "gemini-3.5-flash-lite",
			wantID:     "flash_lite",
			wantTier:   core.TierSmall,
			wantNative: "flash_lite",
		},
		{
			id:         "flash",
			wantID:     "flash",
			wantTier:   core.TierMid,
			wantNative: "flash",
		},
		{
			id:         "pro",
			wantID:     "pro",
			wantTier:   core.TierFrontier,
			wantNative: "pro",
		},
		{
			id:           "gemini-4-carbon",
			wantID:       "gemini-4-carbon",
			wantTier:     core.TierFrontier,
			wantNative:   "pro",
			wantExplicit: true,
			checkEfforts: true,
			wantEfforts:  []string{"low", "medium", "high"},
		},
		{
			id:           "gemini-4-neon",
			wantID:       "gemini-4-neon",
			wantTier:     core.TierFrontier,
			wantNative:   "pro",
			checkEfforts: true,
			wantEfforts:  []string{"low", "medium", "high", "xhigh"},
		},
		{
			id:           "gemini-helium",
			wantID:       "gemini-helium",
			wantTier:     core.TierMid,
			wantNative:   "flash",
			checkEfforts: true,
			wantEfforts:  []string{"low", "medium", "high", "xhigh"},
		},
		{
			id:         "gemini-helium-xhigh",
			wantID:     "gemini-helium",
			wantTier:   core.TierMid,
			wantNative: "flash",
		},
		{
			id:           "gemini-pro-orchestrator",
			wantID:       "gemini-pro-orchestrator",
			wantTier:     core.TierFrontier,
			wantNative:   "pro",
			wantExplicit: true,
			checkEfforts: true,
		},
		{
			id:           "claude-sonnet-5-5",
			wantID:       "claude-sonnet-5-5",
			wantTier:     core.TierMid,
			wantNative:   "",
			checkEfforts: true,
			wantEfforts:  []string{"low", "medium", "high"},
		},
		{
			id:           "claude-opus-5-5",
			wantID:       "claude-opus-5-5",
			wantTier:     core.TierFrontier,
			wantNative:   "",
			checkEfforts: true,
			wantEfforts:  []string{"low", "medium", "high"},
		},
	}

	for _, tc := range cases {
		m, ok := c.LookupByID("antigravity", tc.id)
		if !ok {
			t.Fatalf("LookupByID(antigravity, %q) not found", tc.id)
		}
		if m.ID != tc.wantID {
			t.Errorf("%s: ID = %q, want %q", tc.id, m.ID, tc.wantID)
		}
		if m.Tier != tc.wantTier {
			t.Errorf("%s: Tier = %s, want %s", tc.id, m.Tier, tc.wantTier)
		}
		if m.Native != tc.wantNative {
			t.Errorf("%s: Native = %q, want %q", tc.id, m.Native, tc.wantNative)
		}
		if tc.wantNative == "" && m.WriteName() != tc.wantID {
			t.Errorf("%s: WriteName() = %q, want %q", tc.id, m.WriteName(), tc.wantID)
		}
		if got := c.IsExplicitOnly("antigravity", tc.id); got != tc.wantExplicit {
			t.Errorf("%s: IsExplicitOnly = %v, want %v", tc.id, got, tc.wantExplicit)
		}
		if tc.checkEfforts {
			if got := c.AllowedEfforts("antigravity", tc.id); !reflect.DeepEqual(got, tc.wantEfforts) {
				t.Errorf("%s: AllowedEfforts = %v, want %v", tc.id, got, tc.wantEfforts)
			}
		}
	}

	if got := c.ModelFor("antigravity", core.TierFrontier).ID; got == "gemini-pro-orchestrator" || got == "gemini-4-carbon" {
		t.Errorf("ModelFor(antigravity, TierFrontier) returned explicit_only model %q", got)
	}

	m, ok := c.LookupByID("antigravity", "gemini-5-neon-medium")
	if !ok || m.ID != "gemini-5-neon" || m.Tier != core.TierFrontier || m.Native != "pro" {
		t.Errorf("LookupByID(gemini-5-neon-medium) = %+v, ok=%v; want ID=gemini-5-neon, frontier, pro", m, ok)
	}
	if !c.IsExplicitOnly("antigravity", "gemini-5-carbon-high") {
		t.Error("IsExplicitOnly(antigravity, gemini-5-carbon-high) = false, want true")
	}
}

func TestAntigravityAnthropicModelsNeverEmitGeminiWireNames(t *testing.T) {
	c, err := parse(embeddedJSON)
	if err != nil {
		t.Fatalf("parse embedded catalog: %v", err)
	}
	for _, e := range c.Entries() {
		if e.Harness != "antigravity" || e.Provider != "anthropic" {
			continue
		}
		if e.NativeName != "" {
			t.Errorf("antigravity anthropic entry %q has native_name %q; must not cross pools", e.ID, e.NativeName)
		}
		m, ok := c.LookupByID("antigravity", e.ID)
		if !ok {
			t.Fatalf("LookupByID(antigravity, %q) not found", e.ID)
		}
		if m.WriteName() != e.ID {
			t.Errorf("antigravity anthropic %q WriteName() = %q, want %q", e.ID, m.WriteName(), e.ID)
		}
	}
}
