// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// storedDigest swaps out, the lossless rewrite of a command format's run, for
// the format's stored digest (compressor.StoredDigest) once keep stored the
// raw output: the marker names the retrieve id, so every cut problem comes
// back. With no store (CCR off), an anti-loop rerun of a failed command, a
// format without a digest, or a digest that is not shorter, out stays. A
// panic leaves out unchanged.
func storedDigest(family Family, exitCode int, keep func([]byte) (string, bool), bal balanceConfig, raw, out []byte) (res []byte, ok bool) {
	res = out
	defer func() {
		if recover() != nil {
			res, ok = out, false
		}
	}()
	f := commandFormats[family]
	if keep == nil || f == "" || (exitCode != 0 && bal.bypassFail) {
		return out, false
	}
	// Paths lose the cwd prefix (as StripNoise does), so the budget is spent
	// on problems.
	cwd := ""
	if wd, err := os.Getwd(); (exitCode == 0 || failedRunStripsCwd[f]) && err == nil {
		cwd = wd
	}
	d, ok := compressor.StoredDigest(raw, f, cwd)
	if !ok {
		return out, false
	}
	if len(d)+len(MarkerWithID(len(raw), len(d), longestHintID)) >= len(out) {
		return out, false
	}
	id, stored := keep(append([]byte(nil), raw...))
	if !stored {
		return out, false
	}
	return append(append([]byte{}, d...), MarkerWithID(len(raw), len(d), id)...), true
}
