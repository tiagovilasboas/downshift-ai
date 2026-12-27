// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The capped view of an HTTP fetch (curl, wget -O -).
const (
	// HTTPFetchMinBytes is the shortest response that is capped.
	HTTPFetchMinBytes = 2048
	fetchBodyHead     = 512 // first body bytes kept
	fetchBodyTail     = 256 // last body bytes kept
	fetchMaxDanger    = 30  // danger lines kept from the cut stretch; more stays raw in a small body
	// fetchDangerCapBytes is the body size from which more than
	// fetchMaxDanger danger lines no longer keep the body raw: the first
	// ones are kept, cut short, and the rest counted.
	fetchDangerCapBytes = 64 * 1024
	fetchMaxRatio       = 70 // the view must be under this percent of the input
)

// fetchKeyHeaders are the response headers worth the model's attention; every
// other header is counted and dropped.
var fetchKeyHeaders = map[string]bool{
	"content-type": true, "content-length": true, "content-encoding": true,
	"location": true, "cache-control": true, "etag": true, "last-modified": true,
	"retry-after": true, "server": true,
}

// fetchSecretWords in a header name mark a value that is never shown.
var fetchSecretWords = []string{"cookie", "auth", "token", "secret", "session", "credential", "key"}

// compressHTTPFetch caps a long response: for every status line of the
// transfer (curl -i, -I) the status, and for the last block its key headers,
// then the first and last bytes of the body with a count of what was cut. The
// value of a header whose name looks like a credential (Set-Cookie,
// Authorization, ...) is replaced by [redacted]. A response that is short, a
// status of 400 or more, or a view that is not shorter stays raw.
func compressHTTPFetchView(input []byte, h CommandHint) ([]byte, bool, string) {
	if h.KeepJSON && fetchBodyIsJSON(input, h) {
		return input, false, "http_json_preserved"
	}
	if !h.HTTPHeaders && len(input) >= JSONPruneMinBytes {
		if out, ok, reason := compressJSONPrune(input); ok {
			return out, true, reason
		}
	}
	if h.HTTPHeaders && len(input) >= JSONPruneMinBytes {
		var hb strings.Builder
		if body, ok := writeFetchHeaders(&hb, string(input)); ok && len(body) >= JSONPruneMinBytes {
			if pruned, ok, _ := compressJSONPrune([]byte(body)); ok && hb.Len()+len(pruned) < len(input) {
				hb.Write(pruned)
				return []byte(hb.String()), true, "HTTP JSON response pruned"
			}
		}
	}
	if len(input) < HTTPFetchMinBytes {
		return input, false, "no_compression_gain"
	}
	text := string(input)
	var b strings.Builder
	if h.HTTPHeaders {
		var ok bool
		if text, ok = writeFetchHeaders(&b, text); !ok {
			return input, false, "http_status_preserved"
		}
	}
	kind, view, how := fetchTextView(text)
	view, how = shapeFetchBody(kind, view, how)
	cut := writeFetchBody(&b, view)
	if cut < 0 && how == "" {
		return input, false, "http_danger_lines_preserved"
	}
	if cut < 0 {
		b.WriteString(view)
		cut = 0
	}
	if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
		b.WriteString("\n")
	}
	if cut > 0 || how != "" {
		writeFetchMarker(&b, kind, len(text), how, cut)
	}
	if b.Len()*100 >= len(input)*fetchMaxRatio {
		return input, false, "no_compression_gain"
	}
	return []byte(b.String()), true, "HTTP response capped"
}

// fetchBodyIsJSON reports whether the response body, after any printed header
// blocks, is one JSON document.
func fetchBodyIsJSON(input []byte, h CommandHint) bool {
	body := string(input)
	if h.HTTPHeaders {
		var headers strings.Builder
		body, _ = writeFetchHeaders(&headers, body)
	}
	return json.Valid([]byte(body))
}

// writeFetchMarker says what the view left out of a body of n bytes: how it
// was shaped and how many bytes of the shaped text were cut. Nothing is kept
// elsewhere, so the only way to the whole body is to fetch it again.
func writeFetchMarker(b *strings.Builder, kind string, n int, how string, cut int) {
	fmt.Fprintf(b, "[downshift fetch: %s, %d bytes", kind, n)
	if how != "" {
		b.WriteString("; " + how)
	}
	if cut > 0 {
		fmt.Fprintf(b, "; %d bytes cut", cut)
	}
	b.WriteString("; not kept, rerun for all]\n")
}

// writeFetchHeaders writes the header blocks at the start of text and returns
// the body that follows. It reports false when the text does not start with a
// status line or the last status is 400 or more.
func writeFetchHeaders(b *strings.Builder, text string) (string, bool) {
	if !strings.HasPrefix(text, "HTTP/") {
		return text, false
	}
	for strings.HasPrefix(text, "HTTP/") {
		block, rest := splitHeaderBlock(text)
		lines := strings.Split(strings.ReplaceAll(block, "\r", ""), "\n")
		code := 0
		if f := strings.Fields(lines[0]); len(f) >= 2 {
			code, _ = strconv.Atoi(f[1])
		}
		if code >= 400 || code == 0 {
			return text, false
		}
		b.WriteString(lines[0] + "\n")
		writeKeyHeaders(b, lines[1:], !strings.HasPrefix(rest, "HTTP/"))
		text = rest
	}
	b.WriteString("\n")
	return text, true
}

// splitHeaderBlock splits text at its first blank line (LF or CRLF), in one
// pass over the block.
func splitHeaderBlock(text string) (block, rest string) {
	for i := 0; i < len(text); {
		nl := strings.IndexByte(text[i:], '\n')
		if nl < 0 {
			break
		}
		next := i + nl + 1
		switch {
		case strings.HasPrefix(text[next:], "\n"):
			return strings.TrimSuffix(text[:next-1], "\r"), text[next+1:]
		case strings.HasPrefix(text[next:], "\r\n"):
			return strings.TrimSuffix(text[:next-1], "\r"), text[next+2:]
		}
		i = next
	}
	return text, ""
}

// writeKeyHeaders writes the key headers of one block (all of them for the
// last block, only Location for a redirect hop) and counts the rest.
func writeKeyHeaders(b *strings.Builder, lines []string, last bool) {
	dropped := 0
	for _, l := range lines {
		name, _, found := strings.Cut(l, ":")
		lower := strings.ToLower(strings.TrimSpace(name))
		switch {
		case !found || lower == "":
		case fetchSecretName(lower):
			fmt.Fprintf(b, "%s: [redacted]\n", strings.TrimSpace(name))
			continue
		case fetchKeyHeaders[lower] && (last || lower == "location"), found && reDangerWord.MatchString(l):
			b.WriteString(strings.TrimSpace(l) + "\n")
			continue
		}
		dropped++
	}
	if dropped > 0 {
		fmt.Fprintf(b, "[... %d other headers]\n", dropped)
	}
}

func fetchSecretName(lower string) bool {
	for _, w := range fetchSecretWords {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// writeFetchBody writes the head and tail of body, and between them every line
// of the cut stretch that holds a danger word, whole. It returns the bytes cut.
// A stretch with more than fetchMaxDanger such lines is not cut in a body
// under fetchDangerCapBytes: it returns -1 and writes nothing. In a larger
// body the first fetchMaxDanger are kept, each cut to fetchDangerLineMax.
func writeFetchBody(b *strings.Builder, body string) int {
	if len(body) < fetchTextMinBytes {
		b.WriteString(body)
		return 0
	}
	head := fetchBodyHead
	for head > 0 && !utf8.RuneStart(body[head]) {
		head--
	}
	tail := len(body) - fetchBodyTail
	for tail < len(body) && !utf8.RuneStart(body[tail]) {
		tail++
	}
	var kept []string
	for _, l := range strings.Split(body[head:tail], "\n") {
		if reDangerWord.MatchString(l) {
			kept = append(kept, l)
		}
	}
	cut := tail - head
	if len(kept) > fetchMaxDanger {
		if len(body) < fetchDangerCapBytes {
			return -1
		}
		// A large body with many such lines (a bundle, a long log): the
		// first ones, each cut short, and a count of the rest.
		var d dangerLines
		d.write([]byte(body[head:tail]))
		d.flush()
		b.WriteString(body[:head] + "\n[... " + strconv.Itoa(cut) + " bytes cut ...]\n")
		cut -= d.writeTo(b)
		b.WriteString(body[tail:])
		return max(cut, 1)
	}
	b.WriteString(body[:head] + "\n[... " + strconv.Itoa(cut) + " bytes cut ...]\n")
	for _, l := range kept {
		if len(body) >= fetchDangerCapBytes {
			l = capFetchDangerLine(l)
		}
		b.WriteString(l + "\n")
		cut -= len(l) + 1
	}
	b.WriteString(body[tail:])
	return max(cut, 1)
}

// shapeFetchBody elides large inline base64 runs and slims Markdown prose
// before writeFetchBody cuts the middle, leaving HTML and JSON intact.
func shapeFetchBody(kind, view, how string) (string, string) {
	addHow := func(part string) {
		if how == "" {
			how = part
		} else {
			how += "; " + part
		}
	}
	if len(view) >= minBase64Run {
		if elided, n := elideBase64(view); n > 0 {
			view = elided
			addHow("base64 elided")
		}
	}
	trim := strings.TrimSpace(view)
	isJSON := kind == "application/json" || (len(trim) > 0 && (trim[0] == '{' || trim[0] == '[') && json.Valid([]byte(trim)))
	if kind != "text/html" && !isJSON {
		if slim, ok := slimMarkdown(strings.Split(view, "\n")); ok {
			if joined := strings.Join(slim, "\n"); len(joined) < len(view) {
				view = joined
				addHow("markdown slimmed")
			}
		}
	}
	return view, how
}

// capFetchDangerLine truncates a kept danger line to fetchDangerLineMax bytes
// on a valid UTF-8 rune boundary.
func capFetchDangerLine(l string) string {
	if len(l) <= fetchDangerLineMax {
		return l
	}
	return string(bytes.ToValidUTF8(trimPartialRune([]byte(l[:fetchDangerLineMax])), nil))
}
