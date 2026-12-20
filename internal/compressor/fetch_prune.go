// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"encoding/json"
	"strings"
)

const (
	fetchPruneMinBytes = 512
	fetchPruneMinSaved = 128
)

// PruneFetch semantically prunes a web fetch body before balanced cutting:
// JSON via FormatJSONPrune, HTML via htmlText (dropping scripts/styles/nav/svg
// while keeping danger words and link targets), and Markdown/text via
// slimMarkdown + squeezeText when it saves at least 5% and fetchPruneMinSaved,
// eliding large inline base64 blobs across all formats.
func PruneFetch(input []byte) ([]byte, bool) {
	trim := bytes.TrimSpace(input)
	if len(trim) < fetchPruneMinBytes {
		return nil, false
	}
	if (trim[0] == '{' || trim[0] == '[') && len(trim) >= JSONPruneMinBytes && json.Valid(trim) {
		cur := trim
		changed := false
		if r := CompressCommandOutput(trim, FormatJSONPrune, 0); r.Applied && len(r.Output) > 0 {
			cur = r.Output
			changed = true
		}
		if len(cur) >= minBase64Run {
			if elided, n := elideBase64(string(cur)); n > 0 && json.Valid([]byte(elided)) {
				cur = []byte(elided)
				changed = true
			}
		}
		if changed && len(cur) > 0 && len(cur) < len(input) {
			return cur, true
		}
	}
	if strings.HasPrefix(sniffType(input[:min(len(input), fetchSniffBytes)]), "text/html") {
		text := htmlText(string(input))
		if len(text) >= minBase64Run {
			text, _ = elideBase64(text)
		}
		out := []byte(text)
		if len(out) > 0 && len(out) < len(input) {
			return out, true
		}
		return nil, false
	}
	src := string(input)
	blobs := 0
	if len(src) >= minBase64Run {
		src, blobs = elideBase64(src)
	}
	slim, ok := slimMarkdown(strings.Split(src, "\n"))
	view := squeezeText(src)
	if ok {
		view = squeezeText(strings.Join(slim, "\n"))
	}
	if len(view) > 0 && (len(input)-len(view) >= max(fetchPruneMinSaved, len(input)/20) || (blobs > 0 && len(view) < len(input))) {
		return []byte(view), true
	}
	return nil, false
}
