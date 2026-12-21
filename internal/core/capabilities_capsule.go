// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// CapsuleAfterCompaction reports whether the harness gets the compaction
// capsule (internal/capsule) automatically: it fires SessionStart with source
// "compact" once it has rebuilt the model's context (ReloadsContextOnClear),
// and the hook's additionalContext reaches the model. Derived from declared
// data only. Every other harness still gets the capsule computed, through
// the command form, because it has no post-compaction event Downshift hooks.
func (c HarnessCapabilities) CapsuleAfterCompaction() bool {
	if !c.ReloadsContextOnClear {
		return false
	}
	for _, f := range c.HookModelFields {
		if f == "additionalContext" {
			return true
		}
	}
	return false
}
