// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// ReportsContextPeak reports a harness whose child transcript carries
// per-turn usage, so a subagent's peak context can be measured
// (internal/contextpeak). It is derived, not a separate field.
func (c HarnessCapabilities) ReportsContextPeak() bool {
	return c.UsageSource == UsageTranscript
}
