// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// digestOnlyFormats are the families that have a stored digest but are not
// compacted by compressor.CompressCommandOutput. A failed cargo build, check
// or clippy run goes through the failure compressor, and its digest (which
// needs an error frame, so a clean run has none) replaces that rewrite once
// the raw output is stored. A one-line commit log has no lossless rewrite, so
// only the digest (with CCR on) shortens it. A failed pytest run drops what
// another kept line repeats (pytest_digest.go); a clean run has no digest.
var digestOnlyFormats = map[Family]compressor.Format{
	FamilyCargoBuild:  compressor.FormatCargoBuild,
	FamilyCargoCheck:  compressor.FormatCargoBuild,
	FamilyCargoClippy: compressor.FormatCargoClippy,
	FamilyGitLog:      compressor.FormatGitLog,
	FamilyGitDiff:     compressor.FormatGitDiff,
	FamilyGitShow:     compressor.FormatGitShow,
	FamilyPytest:      compressor.FormatPytest,
	// docker ps and kubectl get pods are compacted by detection; with CCR on
	// the rows that need no look fold into counts.
	FamilyDockerPS:   compressor.FormatDockerPs,
	FamilyKubectlGet: compressor.FormatKubectlPods,
}

// storedDigest swaps out, the lossless rewrite of a command format's run, for
// the format's stored digest (compressor.StoredDigest) once keep stored the
// raw output: the marker names the retrieve id, so every cut problem comes
// back. With no store (CCR off), an anti-loop rerun of a failed command, a
// format without a digest, or a digest that is not shorter, out stays. A
// panic leaves out unchanged. A make run is digested only when it exited 0
// and argv is a plain build (makeBuildRun); make help or make -n stays.
func storedDigest(argv []string, family Family, exitCode int, keep func([]byte) (string, bool), bal balanceConfig, raw, out []byte) (res []byte, ok bool) {
	res = out
	defer func() {
		if recover() != nil {
			res, ok = out, false
		}
	}()
	if family == FamilyMake {
		if exitCode != 0 || keep == nil || !makeBuildRun(argv) {
			return out, false
		}
		return makeStoredDigest(keep, raw, out)
	}
	f := commandFormats[family]
	if f == "" {
		f = digestOnlyFormats[family]
	}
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

// makeStoredDigest is the stored digest of a successful make run: the problem
// lines and the last line (compressor.MakeSuccessDigest), once keep stored the
// raw output. out stays when the digest is not shorter or nothing was stored.
func makeStoredDigest(keep func([]byte) (string, bool), raw, out []byte) ([]byte, bool) {
	d, ok := compressor.MakeSuccessDigest(raw)
	if !ok || len(d)+len(MarkerWithID(len(raw), len(d), longestHintID)) >= len(out) {
		return out, false
	}
	id, stored := keep(append([]byte(nil), raw...))
	if !stored {
		return out, false
	}
	return append(append([]byte{}, d...), MarkerWithID(len(raw), len(d), id)...), true
}
