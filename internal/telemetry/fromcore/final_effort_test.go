// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package fromcore

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// A decision row records the effort the hook left the child on. When the
// adapter set none it wrote nothing, so the row must not carry the tier's
// planned effort as if the child had run at it.
func TestFinalEffort_PlanIsNotRecordedAsApplied(t *testing.T) {
	cases := []struct {
		name string
		d    core.Decision
		want string
	}{
		{"adapter wrote nothing", core.Decision{Effort: core.EffortLow}, telemetry.EffortUnobserved},
		{"adapter left the child on inherit", core.Decision{Effort: core.EffortLow, FinalEffort: telemetry.EffortInherit}, telemetry.EffortInherit},
		{"adapter wrote a level", core.Decision{Effort: core.EffortLow, FinalEffort: "medium"}, "medium"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := finalEffort(tc.d); got != tc.want {
				t.Fatalf("finalEffort = %q, want %q", got, tc.want)
			}
		})
	}
}
