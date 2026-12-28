// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"encoding/json"
	"testing"
)

func TestCompactorShowsWeeklyUsedOfThisHarnessOnly(t *testing.T) {
	s := &Snapshot{}
	if err := json.Unmarshal([]byte(`{"compactor":{"commands":1},"weekly_used_percent":{"codex":41.6}}`), s); err != nil {
		t.Fatal(err)
	}
	for harness, want := range map[string]string{"codex": "42%", "claude-code": ""} {
		got := ""
		for _, r := range Compactor(Speaker{Lang: "en"}, s, harness).Rows {
			if r.Label == "Weekly limit used" {
				got = r.Value
			}
		}
		if got != want {
			t.Errorf("%s: weekly = %q, want %q", harness, got, want)
		}
	}
}
