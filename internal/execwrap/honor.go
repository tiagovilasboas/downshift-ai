// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// Honor verdicts of a post-run row (Event.Honor).
const (
	HonorHonored    = "honored"
	HonorNotFound   = "not_found"
	HonorUnverified = "unverified"
	// HonorNoTranscript is an unverified row whose session transcript could
	// not be read (none on this machine, or none the harness exposes).
	HonorNoTranscript = "no_transcript"
)

// UnverifiedBytes is the cut of a post-run row the transcript check could not
// confirm (Honor unverified or no_transcript): without proof the model got the
// cut output, it is shown apart and not counted as saved. 0 for every other
// row, including rows the check did not run on (stats, the session panel).
func (e Event) UnverifiedBytes() int64 {
	if e.Honor != HonorUnverified && e.Honor != HonorNoTranscript {
		return 0
	}
	return max(0, e.RawBytes-e.EmittedBytes)
}

// NotHonoredBytes is the cut of a post-run row the transcript shows the model
// never received (Honor not_found): the output reached it uncut, so the cut
// saved nothing. 0 for every other row.
func (e Event) NotHonoredBytes() int64 {
	if e.Honor != HonorNotFound {
		return 0
	}
	return max(0, e.RawBytes-e.EmittedBytes)
}
