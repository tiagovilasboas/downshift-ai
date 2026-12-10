// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex_test

import (
	"encoding/json"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/core/decidertest"
)

// Owner rule 2026-12-09: a requested effort is never raised. Before it, a
// confident upshift wrote the frontier tier's effort over the requested low.
func TestHandle_ConfidentUpshiftNeverRaisesRequestedEffort(t *testing.T) {
	decidertest.Use(t, decidertest.Tier(core.TierFrontier))
	smallID := catID(core.TierSmall)
	ev := withCatalogSession(codex.Event{
		ToolName:  "spawn_agent",
		ToolInput: json.RawMessage(`{"message": "redesign the storage layer", "model": "` + smallID + `", "reasoning_effort": "low"}`),
	})
	out, _, d := codex.Handle(ev, cat)
	m := decodeUpdated(t, out)
	if m == nil || m["model"] == smallID {
		t.Fatalf("precondition: want a model rewrite, got %v (verdict %v)", m, d.Verdict)
	}
	if m["reasoning_effort"] != "low" {
		t.Errorf("reasoning_effort = %v, want the requested low", m["reasoning_effort"])
	}
	if d.FinalEffort != "low" {
		t.Errorf("FinalEffort = %q, want low", d.FinalEffort)
	}
}
