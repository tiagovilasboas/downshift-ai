// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// HTTPSecretsReason names a response printed whole but for its secrets.
const HTTPSecretsReason = "HTTP secrets redacted"

// compressHTTPFetch is compressHTTPFetchView with no secret left in what it
// prints. A response the view keeps raw (short, a status of 400 or more, no
// gain) still has the value of each credential header (Set-Cookie,
// Authorization, ...) replaced by [redacted], and every view goes through
// RedactSecrets (tokens, bearer values, URL credentials). The raw response is
// never stored (execwrap rawStoreRefused).
func compressHTTPFetch(input []byte, h CommandHint) ([]byte, bool, string) {
	text := string(input)
	if h.HTTPHeaders {
		text = redactFetchHeaderBlocks(text)
	}
	whole, _ := RedactSecrets(text)
	clean := whole == string(input)
	out, ok, reason := compressHTTPFetchView(input, h)
	if ok {
		if red, _ := RedactSecrets(string(out)); clean || len(input)-len(red) >= redactMinGain {
			return []byte(red), true, reason
		}
	}
	if clean {
		return input, false, reason
	}
	return []byte(whole), true, HTTPSecretsReason
}

// redactFetchHeaderBlocks replaces the value of each credential header in
// every header block of a transfer (a redirect or a 100 Continue prints one
// block per hop). The status lines, the other headers and the body are kept
// as printed.
func redactFetchHeaderBlocks(text string) string {
	lines := strings.SplitAfter(text, "\n")
	inBlock, folded := false, false
	for i, l := range lines {
		bare := strings.TrimRight(l, "\r\n")
		switch {
		case strings.HasPrefix(bare, "HTTP/"):
			inBlock, folded = true, false
		case bare == "":
			inBlock, folded = false, false
		case inBlock && (bare[0] == ' ' || bare[0] == '\t'):
			// A folded line continues the header above it.
			if folded {
				lines[i] = " " + redactedMark + l[len(bare):]
			}
		case inBlock:
			name, _, found := strings.Cut(bare, ":")
			folded = found && fetchSecretName(strings.ToLower(strings.TrimSpace(name)))
			if folded {
				lines[i] = strings.TrimSpace(name) + ": " + redactedMark + l[len(bare):]
			}
		}
	}
	return strings.Join(lines, "")
}

// redactRawOutput redacts the output of a fetch or an environment listing
// that its compressor kept raw, whatever the reason (a non-zero exit, bytes
// that are not UTF-8, a terminal escape). Nothing else changes: the bytes
// outside a secret are the ones printed. It reports false for any other
// format and for output with no secret.
func redactRawOutput(input []byte, f Format, h CommandHint) ([]byte, string, bool) {
	if len(input) == 0 {
		return nil, "", false
	}
	text, reason := string(input), ""
	switch f {
	case FormatHTTPFetch, FormatWgetDownload:
		// The header blocks are read whether or not the command asked for
		// them: a failed or verbose transfer prints them unasked.
		text, reason = redactFetchHeaderBlocks(text), HTTPSecretsReason
		text, _ = RedactSecrets(text)
	case FormatEnvList:
		text, reason = redactEnvRaw(text), EnvRedactedReason
	default:
		return nil, "", false
	}
	if text == string(input) {
		return nil, "", false
	}
	return []byte(text), reason, true
}
