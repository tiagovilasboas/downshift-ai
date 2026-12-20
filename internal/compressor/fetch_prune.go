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
// slimMarkdown + squeezeText when it saves at least 5% and fetchPruneMinSaved.
func PruneFetch(input []byte) ([]byte, bool) {
	trim := bytes.TrimSpace(input)
	if len(trim) < fetchPruneMinBytes {
		return nil, false
	}
	if (trim[0] == '{' || trim[0] == '[') && len(trim) >= JSONPruneMinBytes && json.Valid(trim) {
		r := CompressCommandOutput(trim, FormatJSONPrune, 0)
		if r.Applied && len(r.Output) > 0 && len(r.Output) < len(input) {
			return r.Output, true
		}
	}
	if strings.HasPrefix(sniffType(input[:min(len(input), fetchSniffBytes)]), "text/html") {
		out := []byte(htmlText(string(input)))
		if len(out) > 0 && len(out) < len(input) {
			return out, true
		}
		return nil, false
	}
	slim, ok := slimMarkdown(strings.Split(string(input), "\n"))
	view := squeezeText(string(input))
	if ok {
		view = squeezeText(strings.Join(slim, "\n"))
	}
	if len(view) > 0 && len(input)-len(view) >= max(fetchPruneMinSaved, len(input)/20) {
		return []byte(view), true
	}
	return nil, false
}
