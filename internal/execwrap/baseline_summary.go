// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// BaselineTotals is how the harness's own default output limits change the
// cut, so the capped figures and the uncapped ones they replace are both
// visible. SavedBytes is measured against BaselineBytes; UncappedSavedBytes is
// the same net against the whole raw output (the figure before the limits).
type BaselineTotals struct {
	// BaselineBytes is what the harnesses would have shown of the runs' output
	// by default (Event.BaselineBytes summed); RawBytes is what was printed.
	BaselineBytes int64 `json:"baseline_bytes,omitempty"`
	// RawCutBytes is the gross cut against the whole raw output, before the
	// limits; GrossCutBytes is the capped one.
	RawCutBytes int64 `json:"raw_cut_bytes,omitempty"`
	// UncappedSavedBytes is SavedBytes with no harness limit applied.
	UncappedSavedBytes int64 `json:"uncapped_saved_bytes,omitempty"`
	// CappedRuns counts the runs whose raw output was above their harness's
	// inline limit, so the baseline is the harness's preview or excerpt.
	CappedRuns int64 `json:"capped_runs,omitempty"`
	// OverBaselineRuns and OverBaselineBytes are the runs that emitted more
	// than the harness would have shown by default, and by how much: context
	// Downshift put in beyond the harness default. Shown, not netted.
	OverBaselineRuns  int64 `json:"over_baseline_runs,omitempty"`
	OverBaselineBytes int64 `json:"over_baseline_bytes,omitempty"`
	// RetrievedPastCapBytes is the read-back that covered the part of a raw
	// cut the harness's limit hid anyway, so it is not charged
	// (RetrievedBytes still shows all of it).
	RetrievedPastCapBytes int64 `json:"retrieved_past_cap_bytes,omitempty"`
	// RetrievedPastCutBytes is the read-back beyond each run's counted cut
	// (Event.RetrievedPastCutBytes): read back from a run whose cut was zero
	// after the baseline cap, not honored or unverified, or more than the run
	// cut. Shown, not netted. Each byte read back is in exactly one of
	// RetrievedPastCapBytes, RetrievedPastCutBytes and the part netted.
	RetrievedPastCutBytes int64 `json:"retrieved_past_cut_bytes,omitempty"`
	// Limit is the success limit of the capped rows, for the text; LimitMixed
	// is true when rows carried different limits (several harnesses).
	Limit      OutputLimit `json:"-"`
	LimitMixed bool        `json:"-"`
}

// addBaseline counts one row: every row's uncapped net, and the baseline
// figures of a run.
func (b *BaselineTotals) addBaseline(ev Event) {
	b.UncappedSavedBytes += ev.UncappedNetSavedBytes()
	if ev.NotARun() {
		return
	}
	base := ev.BaselineBytes()
	b.BaselineBytes += base
	b.RawCutBytes += ev.RawCutBytes()
	b.RetrievedPastCapBytes += ev.RetrievedBytes - ev.chargedRetrievedBytes()
	b.RetrievedPastCutBytes += ev.RetrievedPastCutBytes()
	if ev.EmittedBytes > base {
		b.OverBaselineRuns++
		b.OverBaselineBytes += ev.EmittedBytes - base
	}
	if base < ev.RawBytes {
		b.CappedRuns++
	}
	if ev.Limit.InlineBytes > 0 && (ev.ExitClass == ExitClassZero || ev.ExitClass == "") {
		b.noteLimit(ev.Limit)
	}
}

// noteLimit keeps the success limit for the text, marking a mix.
func (b *BaselineTotals) noteLimit(l OutputLimit) {
	switch {
	case b.Limit == (OutputLimit{}):
		b.Limit = l
	case b.Limit != l:
		b.LimitMixed = true
	}
}
