// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package readout

import (
	"reflect"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// Every outcome field is summed: one left out makes a row's parts miss its n.
func TestOutcomesByOriginSumsEveryOutcome(t *testing.T) {
	var c OutcomeCounts
	v := reflect.ValueOf(&c).Elem()
	for i := range v.NumField() {
		v.Field(i).SetInt(int64(i + 1))
	}
	row := OutcomeMatrixRow{Origin: telemetry.OriginOrchestratorBelow, N: 1, Outcomes: c}
	got := OutcomesByOrigin([]OutcomeMatrixRow{row, row})
	if len(got) != 1 {
		t.Fatalf("%d rows, want 1", len(got))
	}
	sum := reflect.ValueOf(got[0].Outcomes)
	for i := range sum.NumField() {
		if sum.Field(i).Int() != int64(2*(i+1)) {
			t.Errorf("%s = %d, want %d", sum.Type().Field(i).Name, sum.Field(i).Int(), 2*(i+1))
		}
	}
}
