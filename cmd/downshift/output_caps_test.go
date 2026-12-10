// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// TestHarnessOutputCapsMirrorsCapabilities: the reader's limits are the
// declared capabilities, harness by harness, and a harness with none is absent.
func TestHarnessOutputCapsMirrorsCapabilities(t *testing.T) {
	got := harnessOutputCaps()
	for _, n := range core.AllHarnessCaps() {
		c := n.Caps.OutputCapFor(core.CategoryShell)
		set, ok := got[n.Harness][execwrap.DeliveryShell]
		if c.Success.InlineBytes <= 0 && c.Failure.InlineBytes <= 0 {
			if ok {
				t.Errorf("%s: no declared limit, got %+v", n.Harness, set)
			}
			continue
		}
		if set.Success != execwrap.OutputLimit(c.Success) || set.Failure != execwrap.OutputLimit(c.Failure) {
			t.Errorf("%s: got %+v, want %+v", n.Harness, set, c)
		}
	}
}
