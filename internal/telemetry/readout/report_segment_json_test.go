// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHarnessReportJSONOmitsCompactorTotals(t *testing.T) {
	var r Report
	r.SetCompactor(0, 0)
	b, err := json.Marshal(HarnessReport{Harness: "codex", Current: true, Report: r})
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"compactor_saved_bytes", "compactor_tokens_estimate", "tokens_saved_estimate"} {
		if strings.Contains(string(b), k) {
			t.Errorf("segment JSON carries %s: %s", k, b)
		}
	}
	if !strings.Contains(string(b), `"harness":"codex"`) || !strings.Contains(string(b), `"routing_tokens"`) {
		t.Errorf("segment lost its fields: %s", b)
	}
	whole, _ := json.Marshal(r)
	if !strings.Contains(string(whole), "compactor_saved_bytes") {
		t.Error("the whole report must keep the totals")
	}
}
