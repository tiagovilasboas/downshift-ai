// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "strings"

// A large text body of an HTTP fetch is shaped before its head and tail are
// kept: an HTML page becomes its text (title, headings, paragraphs, link
// targets), any other text loses trailing blanks and runs of blank lines. The
// fetch families never store their raw output, so what is dropped is gone and
// the marker names it. A body under fetchTextMinBytes is never shaped.
const fetchTextMinBytes = 2048

// fetchTextView returns the sniffed type of body, the text shown for it and
// how that text was made ("" when it is body unchanged).
func fetchTextView(body string) (kind, view, how string) {
	kind, _, _ = strings.Cut(sniffType([]byte(body[:min(len(body), fetchSniffBytes)])), ";")
	if len(body) < fetchTextMinBytes {
		return kind, body, ""
	}
	if kind == "text/html" {
		return kind, htmlText(body), "as text without scripts, styles, navigation and tags"
	}
	if v := squeezeText(body); v != body {
		return kind, v, "without trailing blanks and repeated blank lines"
	}
	return kind, body, ""
}

// squeezeText drops the blanks that end each line and every blank line that
// follows another one.
func squeezeText(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blank := false
	for _, l := range lines {
		l = strings.TrimRight(l, " \t\r")
		if l == "" && blank {
			continue
		}
		blank = l == ""
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}
