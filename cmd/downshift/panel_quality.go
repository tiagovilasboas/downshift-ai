// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import "github.com/tiagovilasboas/downshift-ai/internal/accounting"

// withQuality sets what the panel says about its saved figure: the honor check
// state (honor_checked, honor_hint) and the data-quality block.
func (p *panelOut) withQuality(v execView) {
	p.DataQuality = v.Quality(p.TokensSavedScope)
	p.HonorChecked = p.DataQuality.Honor.State == accounting.HonorStateChecked
	p.HonorHint = p.DataQuality.Honor.Note
}

// withQuality adds the saving's scope and check state to the brief panel, so a
// short figure is never read as the verified net of an unstated window.
func (b panelBrief) withQuality(scope string, q accounting.DataQuality) panelBrief {
	b.TokensSavedScope = scope
	b.DataQuality = &q
	return b
}
