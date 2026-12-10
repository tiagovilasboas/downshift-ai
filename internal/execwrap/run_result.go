// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// Result is what one Run did. It holds no command text and no output.
type Result struct {
	ExitCode     int
	ExitClass    string
	Family       Family
	RawBytes     int64 // stdout plus stderr the program wrote
	EmittedBytes int64 // stdout plus stderr the wrapper wrote
	Compacted    bool
	// Folded is true when the compacted output is a lossy fold with the raw
	// kept in CCR, not the lossless compressor. Compacted is true as well.
	Folded bool
	// Passthrough is the Passthrough* reason when Compacted is false.
	Passthrough string
	// PassthroughDetail is the Detail* code refining PassthroughUnrecognized;
	// empty for every other reason.
	PassthroughDetail string
	// KeptID is the CCR id the compacted output names, empty when the raw
	// output was not kept. It is a hash of the stored text, never the text.
	KeptID string
	// KeptIDs holds any secondary CCR ids stored by the same run (for example
	// when stderr or search paths compacted alongside the primary output).
	KeptIDs []string
	// NoteBytes is the text Downshift itself wrote to the streams the model
	// reads that no program printed and EmittedBytes does not count: the
	// refusal, the start failure (command not found), the usage line, the
	// timed-out note and the anti-loop warning. EventFrom logs it as the row's
	// AddedBytes, so it is netted once, as added context.
	NoteBytes int64
}
