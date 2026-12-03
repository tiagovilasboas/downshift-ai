// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Stored digest of a failed pytest run. It prints only once CCR stored the
// raw output, so what it drops comes back with `downshift retrieve`. It starts
// from the failed-run rewrite and removes what another kept line repeats:
//   - the "_ test _" header of a run with one failure, which its FAILED line
//     names;
//   - the "> source" lines (the E line shows the values).
// Every FAILED and ERROR line, every E line and every "file:line: Error" line
// stay whole: they are what a reader greps a failed run for.

var rePytestDigestHeader = lazyre.New(`^_ .+ _$`)

func pytestFailedDigest(input []byte) ([]byte, bool) {
	r := CompressFailed(input, FormatPytest)
	if !r.Applied {
		return nil, false
	}
	lines := strings.Split(strings.TrimSuffix(string(r.Output), "\n"), "\n")
	headers, failed := 0, 0
	for _, l := range lines {
		switch {
		case rePytestDigestHeader.MatchString(l):
			headers++
		case strings.HasPrefix(l, "FAILED "):
			failed++
		}
	}
	if failed == 0 {
		return nil, false
	}
	var b strings.Builder
	for _, l := range lines {
		switch {
		case headers == 1 && rePytestDigestHeader.MatchString(l):
			continue
		case strings.HasPrefix(l, "> "):
			continue
		}
		b.WriteString(l + "\n")
	}
	return []byte(b.String()), true
}
