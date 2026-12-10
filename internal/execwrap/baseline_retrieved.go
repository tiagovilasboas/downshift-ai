// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// A row's read-back splits in two: the part the harness's cap hid anyway
// (RetrievedBytes - chargedRetrievedBytes, not charged) and the part charged
// to the run, all of it subtracted from the run's net, which may go negative.
// RetrievedPastCutBytes is an "of which" of the charged part.

// chargedRetrievedBytes is the read-back subtracted from the run. Bytes read
// back first cover the part of the cut the harness's cap would have hidden
// anyway (the harness keeps that overflow for the model to read too); every
// byte past that entered the context because of Downshift and is charged in
// full, even past the run's own cut and on a run whose cut counts zero.
func (e Event) chargedRetrievedBytes() int64 {
	return max(0, e.RetrievedBytes-max(0, e.RawCutBytes()-e.CutBytes()))
}

// RetrievedPastCutBytes is the part of the charged read-back beyond the cut
// the run counts as saved (zero when not honored or unverified): the bytes
// that took the run's net below zero. Informational: it is already inside the
// subtraction, never subtracted again.
func (e Event) RetrievedPastCutBytes() int64 {
	return max(0, e.chargedRetrievedBytes()-e.countedCut(e.CutBytes()))
}
