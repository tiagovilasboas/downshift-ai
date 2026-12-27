// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import (
	"bytes"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

var (
	rePEMKeyBegin = lazyre.New(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY[A-Z0-9 ]*-----`)
	rePEMKeyEnd   = lazyre.New(`-----END [A-Z0-9 ]*PRIVATE KEY[A-Z0-9 ]*-----`)
	// rePEMBody is a line holding only base64, after the prefix a diff,
	// `cat -n` or `grep -n` puts before it. The "=" in front opens a PGP
	// checksum line.
	rePEMBody = lazyre.New(`^[ \t]*(?:\S*[:\t|>\-])?[ \t]*=?[A-Za-z0-9+/]+={0,2}\s*$`)
)

// pemKeyReopens reports whether a private key opens after the last END marker
// of l, as when files with no final newline are printed one after the other.
func pemKeyReopens(l []byte) bool {
	end := bytes.LastIndex(l, []byte("-----END "))
	return end >= 0 && rePEMKeyBegin.Match(l[end:])
}

// endsCutKey reports whether l, outside any block, ends a private key whose
// BEGIN marker is not in the output (`tail key.pem`).
func endsCutKey(l []byte) bool {
	head, _, _ := bytes.Cut(l, []byte("-----BEGIN "))
	return rePEMKeyEnd.Match(head)
}

// withholdCutKey withholds the unbroken run of key body lines above line end.
// It matches the lines of raw, since lines may already hold redacted text, and
// returns them for the next call (orig is nil on the first). A one-word line
// right above the body looks like body and goes with it.
func withholdCutKey(lines, orig [][]byte, raw []byte, end int) [][]byte {
	if orig == nil {
		orig = bytes.Split(raw, []byte("\n"))
	}
	for i := end - 1; i >= 0 && rePEMBody.Match(orig[i]); i-- {
		lines[i] = []byte(redactedLine)
	}
	return orig
}
