// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPeakContextShownAndFlagged(t *testing.T) {
	cases := []struct {
		name      string
		peak, cap int64
		right     string
		over      bool
	}{
		{"unmeasured adds nothing", 0, 200_000, "running · 30s", false},
		{"under the threshold", 150_000, 200_000, "running · 30s · ctx 150.0k", false},
		{"at the threshold is not over", 200_000, 200_000, "running · 30s · ctx 200.0k", false},
		{"over the threshold", 212_400, 200_000, "running · 30s · ctx 212.4k!", true},
		{"no threshold flags none", 900_000, 0, "running · 30s · ctx 900.0k", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := agent(Running, 0)
			a.PeakContext = c.peak
			v := Build(Input{Snap: snap(t, ""), Now: now, Lang: "en", ContextThreshold: c.cap,
				Roster: Roster{Agents: []Agent{a}}})
			row := v.Agents.Rows[0]
			if row.Right != c.right || row.OverContext != c.over {
				t.Errorf("row = %q over=%v, want %q over=%v", row.Right, row.OverContext, c.right, c.over)
			}
			if c.peak > 0 && row.PeakContext != c.peak {
				t.Errorf("peak_context = %d", row.PeakContext)
			}
			if all := v.Agents.All[0]; all.Right != row.Right {
				t.Errorf("all row = %q", all.Right)
			}
		})
	}
}

func TestPeakContextJSONIsAdditive(t *testing.T) {
	raw, _ := json.Marshal(AgentLine{Mark: "◐"})
	if strings.Contains(string(raw), "peak_context") || strings.Contains(string(raw), "over_context") {
		t.Errorf("unmeasured row carries the field: %s", raw)
	}
	raw, _ = json.Marshal(AgentLine{PeakContext: 212_400, OverContext: true})
	if !strings.Contains(string(raw), `"peak_context":212400`) || !strings.Contains(string(raw), `"over_context":true`) {
		t.Errorf("measured row = %s", raw)
	}
}
