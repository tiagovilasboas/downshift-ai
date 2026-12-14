// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package effort

import "github.com/tiagovilasboas/downshift-ai/internal/core"

// Rank orders the cross-harness effort vocabulary. Unknown values rank -1.
func Rank(v string) int {
	for i, e := range effortLevels {
		if v == e {
			return i
		}
	}
	return -1
}

// Allowed reports whether a hook may write effort value over the requested
// one. A confident, unheld decision may set any effort. A decision the
// guardrails held writes no effort. An unconfident, unheld decision writes
// effort only alongside a model rewrite, and never lowers it.
func Allowed(d core.Decision, requested, value string, modelRewritten bool) bool {
	if d.Confident && len(d.Corrections) == 0 {
		return true
	}
	if d.Checked && d.SafeVerdict != d.Verdict {
		return false
	}
	if !modelRewritten {
		return false
	}
	if Rank(requested) < 0 {
		return true
	}
	return Rank(value) >= Rank(requested)
}
