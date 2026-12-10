// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// harnessOutputCaps is every harness's default output limits as plain data
// for the exec log reader (execwrap.ApplyOutputCaps): accounting may not
// import core, so the edge converts the capabilities once.
func harnessOutputCaps() execwrap.OutputCaps {
	out := execwrap.OutputCaps{}
	for _, n := range core.AllHarnessCaps() {
		for kind, c := range n.Caps.OutputCaps {
			if c.Success.InlineBytes <= 0 && c.Failure.InlineBytes <= 0 {
				continue
			}
			if out[n.Harness] == nil {
				out[n.Harness] = map[string]execwrap.OutputCapSet{}
			}
			out[n.Harness][string(kind)] = execwrap.OutputCapSet{
				Success: execwrap.OutputLimit(c.Success),
				Failure: execwrap.OutputLimit(c.Failure),
			}
		}
	}
	return out
}
