// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import "testing"

// The orchestrator is at work during its own turn, with no agent running.
func TestOrchestratorIsBusyInItsOwnTurn(t *testing.T) {
	for _, busy := range []bool{true, false} {
		v := Build(Input{Snap: snap(t, ""), Now: now, Lang: "en", WithState: true,
			Roster: Roster{RootModel: "m", RootBusy: busy, Agents: []Agent{agent(Completed, 0)}}})
		if v.Agents.Root.Active != busy || v.State.RootBusy != busy {
			t.Errorf("busy %v: root active %v, state %v", busy, v.Agents.Root.Active, v.State.RootBusy)
		}
	}
}
