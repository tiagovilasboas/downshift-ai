// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"sort"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// ModelNet includes the context charged to this pair. Unknown models remain
// visible instead of attributing old costs to the most recent model.
type ModelNet struct {
	Harness    string          `json:"harness"`
	Model      string          `json:"model"`
	SavedBytes int64           `json:"saved_bytes"`
	AddedBytes int64           `json:"added_bytes"`
	Tokens     int64           `json:"tokens"`
	TokenRatio tokencalib.View `json:"token_ratio"`
}

type modelKey struct{ harness, model string }

func modelKeyOf(e execwrap.Event) modelKey {
	h := e.Harness
	if h == "" {
		h = UnknownHarness
	}
	return modelKey{h, tokencalib.ModelID(e.Model)}
}

type modelBytes map[modelKey]int64

// Round once for a shared conversion factor (including the fallback).
func (b modelBytes) tokens(c tokencalib.Calibration) int64 {
	totals := map[tokencalib.Calibration]int64{}
	for key, n := range b {
		cal := c.For(key.harness, key.model)
		if !cal.Calibrated() {
			cal = tokencalib.Calibration{}
		}
		totals[cal] += n
	}
	var tokens int64
	for cal, n := range totals {
		tokens += cal.Tokens(n)
	}
	return tokens
}

func modelTotals(evs []execwrap.Event, c tokencalib.Calibration) ([]ModelNet, int64, int64) {
	saved, added := modelBytes{}, modelBytes{}
	var keys []modelKey
	for _, e := range evs {
		if e.NotARun() && e.AddedBytes == 0 {
			continue
		}
		key := modelKeyOf(e)
		if _, ok := saved[key]; !ok {
			keys = append(keys, key)
		}
		saved[key] += e.NetSavedBytes()
		added[key] += e.AddedBytes
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].harness != keys[j].harness {
			return keys[i].harness < keys[j].harness
		}
		return keys[i].model < keys[j].model
	})
	var rows []ModelNet
	var total int64
	used := map[tokencalib.Calibration]int64{}
	for _, k := range keys {
		cal := c.For(k.harness, k.model)
		if !cal.Calibrated() {
			cal = tokencalib.Calibration{}
		}
		before := used[cal]
		used[cal] += saved[k]
		delta := cal.Tokens(used[cal]) - cal.Tokens(before)
		model := k.model
		if model == "" {
			model = "unknown"
		}
		rows = append(rows, ModelNet{Harness: k.harness, Model: model, SavedBytes: saved[k], AddedBytes: added[k], Tokens: delta, TokenRatio: cal.View()})
		total += delta
	}
	return rows, total, added.tokens(c)
}

func ratioForRows(rows []ModelNet, c tokencalib.Calibration) (string, tokencalib.View) {
	if c.Profiles == nil {
		return c.Label(), c.View()
	}
	var first tokencalib.Calibration
	for i, r := range rows {
		model := r.Model
		if model == "unknown" {
			model = ""
		}
		cal := c.For(r.Harness, model)
		if !cal.Calibrated() {
			cal = tokencalib.Calibration{}
		}
		if i > 0 && cal != first {
			return "estimate by harness and model (see by_model)", tokencalib.View{Source: "mixed"}
		}
		first = cal
	}
	return first.Label(), first.View()
}
