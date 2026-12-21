// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

import "testing"

func TestReportsContextPeak(t *testing.T) {
	if !(HarnessCapabilities{UsageSource: UsageTranscript}).ReportsContextPeak() {
		t.Error("a transcript usage source reports the context peak")
	}
	for _, src := range []string{"", UsagePayload, UsageNone} {
		if (HarnessCapabilities{UsageSource: src}).ReportsContextPeak() {
			t.Errorf("UsageSource %q must not report the context peak", src)
		}
	}
}
