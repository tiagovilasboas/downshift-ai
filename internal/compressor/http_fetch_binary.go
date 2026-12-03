// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"net/http"
	"strings"
	"unicode/utf8"
)

// A binary body of an HTTP fetch (curl, wget -O -) is never shown: it is
// replaced by one line with its size, the start of its sha256 and its sniffed
// type. The fetch families never store their raw output (a URL or a header may
// carry a token), so the summary is lossy by design and says the body was not
// shown. Every other format keeps binary output raw (CompressCommandOutputHint).
const (
	fetchBinaryWindow = 8192 // body bytes read to decide binary
	fetchSniffBytes   = 512  // body bytes http.DetectContentType reads
	fetchSumHex       = 16   // hex digits of the sha256 shown
)

// FetchBinaryReason is the Result.Reason of a binary body replaced by its summary.
const FetchBinaryReason = "HTTP binary body summarised; body not shown"

// FetchDigest is the running summary of a binary fetch body: its byte count,
// sha256 and first bytes. The view of the response headers (curl -i), when
// printed, is kept redacted as compressHTTPFetch writes it.
type FetchDigest struct {
	headers string
	sniff   []byte
	n       int64
	sum     hash.Hash
}

// NewFetchDigest starts a digest from the first bytes of a fetch's stdout. It
// reports false, and the output stays as it is, when the headers (h.HTTPHeaders)
// do not parse or carry a status of 400 or more, or when the body is not
// binary (fetchBinaryBody).
func NewFetchDigest(head []byte, h CommandHint) (*FetchDigest, bool) {
	var b strings.Builder
	body := head
	if h.HTTPHeaders {
		rest, ok := writeFetchHeaders(&b, string(head))
		if !ok {
			return nil, false
		}
		body = head[len(head)-len(rest):]
	}
	if !fetchBinaryBody(body) {
		return nil, false
	}
	d := &FetchDigest{headers: b.String(), sum: sha256.New()}
	d.Write(body)
	return d, true
}

// Write adds the next body bytes to the digest. It never fails.
func (d *FetchDigest) Write(p []byte) {
	if room := fetchSniffBytes - len(d.sniff); room > 0 {
		d.sniff = append(d.sniff, p[:min(room, len(p))]...)
	}
	d.n += int64(len(p))
	d.sum.Write(p)
}

// View is the header view (if any) and the one summary line of the body.
func (d *FetchDigest) View() []byte {
	sum := hex.EncodeToString(d.sum.Sum(nil))[:fetchSumHex]
	headers, _ := RedactSecrets(d.headers)
	return fmt.Appendf([]byte(headers), "[downshift fetch: binary body not shown: %d bytes, sha256 %s, type %s]\n", d.n, sum, sniffType(d.sniff))
}

// compressFetchBinary replaces a binary body held whole by its summary.
func compressFetchBinary(input []byte, h CommandHint) ([]byte, bool) {
	d, ok := NewFetchDigest(input, h)
	if !ok {
		return nil, false
	}
	return d.View(), true
}

// fetchBinaryBody reports whether body is binary: a NUL byte in its first
// fetchBinaryWindow bytes, or bytes there that are not UTF-8 while the
// sniffed type is not text. UTF-8 text with accents is valid UTF-8, and a
// Latin-1 page sniffs as text: both stay text.
func fetchBinaryBody(body []byte) bool {
	w := body[:min(len(body), fetchBinaryWindow)]
	if len(w) == 0 {
		return false
	}
	if bytes.IndexByte(w, 0) >= 0 {
		return true
	}
	if len(w) < len(body) {
		w = trimPartialRune(w)
	}
	if utf8.Valid(w) {
		return false
	}
	return !strings.HasPrefix(http.DetectContentType(w), "text/")
}

// trimPartialRune drops a rune the window cut in the middle (at most 3 bytes).
func trimPartialRune(w []byte) []byte {
	for i := 1; i <= utf8.UTFMax-1 && i <= len(w); i++ {
		if utf8.RuneStart(w[len(w)-i]) {
			if !utf8.FullRune(w[len(w)-i:]) {
				return w[:len(w)-i]
			}
			break
		}
	}
	return w
}

// sniffType names the type of a body from its first bytes: the executable
// formats net/http does not know, then http.DetectContentType.
func sniffType(head []byte) string {
	switch {
	case bytes.HasPrefix(head, []byte("\x7fELF")):
		return "application/x-elf"
	case bytes.HasPrefix(head, []byte("\xcf\xfa\xed\xfe")), bytes.HasPrefix(head, []byte("\xce\xfa\xed\xfe")):
		return "application/x-mach-binary"
	}
	return http.DetectContentType(head)
}
