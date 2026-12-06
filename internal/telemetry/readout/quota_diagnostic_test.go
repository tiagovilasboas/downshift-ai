// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
)

func quotaDecisionEvent(id, harness, quotaStatus string, creditHeld bool) telemetry.Event {
	return telemetry.Event{
		CorrelationID: id,
		Timestamp:     time.Now().UTC().Format(time.RFC3339Nano),
		Harness:       harness,
		Outcome:       telemetry.OutcomeRewriteEmitted,
		Complexity:    "TRIVIAL",
		FromModel:     "claude-opus-5-5",
		ToModel:       "claude-haiku-5-5",
		Tier:          "SMALL",
		Verdict:       "DOWNSHIFT",
		QuotaStatus:   quotaStatus,
		CreditHeld:    creditHeld,
	}
}

func TestPrintStats_QuotaUnknownDiagnostic(t *testing.T) {
	cases := []struct {
		name     string
		events   []telemetry.Event
		detail   bool
		wantNote bool
	}{
		{
			name:     "100% unknown in detail prints diagnostic",
			events:   []telemetry.Event{quotaDecisionEvent("q1", "claude-code", "", false)},
			detail:   true,
			wantNote: true,
		},
		{
			name: "available quota suppresses diagnostic",
			events: []telemetry.Event{
				quotaDecisionEvent("q1", "claude-code", "", false),
				quotaDecisionEvent("q2", "claude-code", readout.QuotaAvailable, false),
			},
			detail:   true,
			wantNote: false,
		},
		{
			name:     "held quota suppresses diagnostic",
			events:   []telemetry.Event{quotaDecisionEvent("q1", "claude-code", "", true)},
			detail:   true,
			wantNote: false,
		},
		{
			name:     "headline mode without detail omits diagnostic",
			events:   []telemetry.Event{quotaDecisionEvent("q1", "claude-code", "", false)},
			detail:   false,
			wantNote: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			readout.PrintStats(tc.events, readout.StatsOptions{Days: 7, Detail: tc.detail}, &b)
			got := b.String()
			hasNote := strings.Contains(got, readout.QuotaUnknownNote)
			if hasNote != tc.wantNote {
				t.Errorf("hasNote = %v, want %v\noutput:\n%s", hasNote, tc.wantNote, got)
			}
		})
	}
}
