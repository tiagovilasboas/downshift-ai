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
	inBlock := false
	for i, l := range lines {
		bare := strings.TrimRight(l, "\r\n")
		switch {
		case strings.HasPrefix(bare, "HTTP/"):
			inBlock = true
		case bare == "":
			inBlock = false
		case inBlock:
			name, _, found := strings.Cut(bare, ":")
			if found && fetchSecretName(strings.ToLower(strings.TrimSpace(name))) {
				lines[i] = strings.TrimSpace(name) + ": " + redactedMark + l[len(bare):]
			}
		}
	}
	return strings.Join(lines, "")
}
