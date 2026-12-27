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
	prefix := keyLinePrefix(orig[end])
	for i := end - 1; i >= 0 && (rePEMBody.Match(orig[i]) || prefixedKeyBody(orig[i], prefix)); i-- {
		lines[i] = []byte(redactedLine)
	}
	return orig
}

var (
	rePEMWord  = lazyre.New(`^=?[A-Za-z0-9+/]+={0,2}$`)
	reDigitRun = lazyre.New(`[0-9]+`)
)

// keyLinePrefix is what a log tool printed before the END marker of l, as in
// `app-1  | -----END ...` or a timestamp, in the form linePrefix compares.
func keyLinePrefix(l []byte) string {
	at := rePEMKeyEnd.Get().FindIndex(l)
	if at == nil {
		return ""
	}
	return linePrefix(bytes.Fields(l[:at[0]]))
}

// linePrefix joins words with every number read as 0, so that a timestamp or a
// counter does not tell one line's prefix from the next one's.
func linePrefix(words [][]byte) string {
	return reDigitRun.ReplaceAllString(string(bytes.Join(words, []byte(" "))), "0")
}

// prefixedKeyBody reports whether l is prefix and then one base64 word.
func prefixedKeyBody(l []byte, prefix string) bool {
	words := bytes.Fields(l)
	n := len(words) - 1
	return prefix != "" && n > 0 && rePEMWord.Match(words[n]) && linePrefix(words[:n]) == prefix
}
