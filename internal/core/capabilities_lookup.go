// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// CapsFor returns the declared capabilities of a harness by id.
func CapsFor(harness string) (HarnessCapabilities, bool) {
	for _, n := range AllHarnessCaps() {
		if n.Harness == harness {
			return n.Caps, true
		}
	}
	return HarnessCapabilities{}, false
}

// NamedCaps pairs a harness id with its declared capabilities.
type NamedCaps struct {
	Harness string
	Caps    HarnessCapabilities
}
