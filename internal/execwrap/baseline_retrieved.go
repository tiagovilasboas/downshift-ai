// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// A row's read-back splits three ways, each byte in exactly one: the part the
// harness's cap hid anyway (RetrievedBytes - chargedRetrievedBytes, not
// charged), the part netted against the row's counted cut (nettedRetrieved)
// and the rest (RetrievedPastCutBytes, shown and never netted).

// chargedRetrievedBytes is the read-back counted against the run. Bytes read
// back first cover the part of the cut the harness's cap would have hidden
// anyway (the harness keeps that overflow for the model to read too); the rest
// is netted against the row's counted cut and never past it
// (nettedRetrieved).
func (e Event) chargedRetrievedBytes() int64 {
	return max(0, e.RetrievedBytes-(e.RawCutBytes()-e.CutBytes()))
}

// RetrievedPastCutBytes is the read-back of this row beyond the cut it counts
// as saved: the cut is zero after the baseline cap (Downshift emitted more than
// the harness would have shown) or a cut the harness did not honor or the
// check could not confirm, or the agent read back more than was cut. A saving
// that was never counted cannot be taken back, so these bytes are shown apart
// and never netted.
func (e Event) RetrievedPastCutBytes() int64 {
	charged := e.chargedRetrievedBytes()
	return charged - e.nettedRetrieved(e.CutBytes(), charged)
}

// nettedRetrieved is the read-back subtracted from a row: what was charged,
// up to the row's counted cut, so a row's read-back never takes its net below
// zero and never takes back a saving that was not counted.
func (e Event) nettedRetrieved(cut, retrieved int64) int64 {
	return min(max(0, retrieved), e.countedCut(cut))
}
