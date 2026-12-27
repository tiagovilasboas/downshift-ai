// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const fetchSecretValue = "abc123def456SECRET"

func fetchResponse(status string, body string) string {
	return "HTTP/2 " + status + "\r\n" +
		"content-type: text/html\r\n" +
		"set-cookie: session=" + fetchSecretValue + "; HttpOnly\r\n" +
		"Authorization: Bearer " + fetchSecretValue + "\r\n" +
		"x-api-key: " + fetchSecretValue + "\r\n" +
		"x-trace-id: 77\r\nvary: accept\r\n\r\n" + body
}

func TestHTTPFetchCapsHeadersAndBody(t *testing.T) {
	body := strings.Repeat("<p>line of a long page</p>\n", 300)
	in := fetchResponse("200", body)
	out, ok, _ := compressHTTPFetch([]byte(in), CommandHint{HTTPHeaders: true})
	if !ok {
		t.Fatal("not compacted")
	}
	text := string(out)
	for _, want := range []string{
		"HTTP/2 200\n", "content-type: text/html\n", "set-cookie: [redacted]\n",
		"Authorization: [redacted]\n", "x-api-key: [redacted]\n", "[... 2 other headers]\n",
		"bytes cut ...]\n", "[downshift fetch: text/html, 8100 bytes; as text, no scripts", "bytes cut; not kept, rerun for all]",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("view lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, fetchSecretValue) || strings.Contains(text, "Bearer") || strings.Contains(text, "\r") {
		t.Errorf("view shows a credential or a CR:\n%s", text)
	}
	if len(out) > 2200 {
		t.Errorf("view is %d bytes", len(out))
	}
}

func TestHTTPFetchBodyOnlyAndRedirects(t *testing.T) {
	body := strings.Repeat("héllo wörld ünïcode\n", 200)
	out, ok, _ := compressHTTPFetch([]byte(body), CommandHint{})
	if !ok || !strings.Contains(string(out), "bytes cut ...]") || !validUTF8(out) {
		t.Fatalf("body only: ok=%v valid=%v", ok, validUTF8(out))
	}
	hop := "HTTP/1.1 302 Found\r\nlocation: https://example.com/next\r\nset-cookie: s=" + fetchSecretValue + "\r\n\r\n"
	in := hop + fetchResponse("200", strings.Repeat("x", 4000)+"\n")
	out, ok, _ = compressHTTPFetch([]byte(in), CommandHint{HTTPHeaders: true})
	text := string(out)
	if !ok || !strings.Contains(text, "HTTP/1.1 302 Found\nlocation: https://example.com/next\nset-cookie: [redacted]\nHTTP/2 200\n") || strings.Contains(text, fetchSecretValue) {
		t.Errorf("redirect chain: ok=%v\n%s", ok, text)
	}
}

func validUTF8(b []byte) bool { return strings.ToValidUTF8(string(b), "") == string(b) }

func TestHTTPFetchStaysRaw(t *testing.T) {
	long := strings.Repeat("a line of the body\n", 300)
	for _, tc := range []struct {
		name, in string
		hint     CommandHint
		cause    string
	}{
		{"short", "HTTP/2 200\r\ncontent-type: text/plain\r\n\r\nok\n", CommandHint{HTTPHeaders: true}, "no_compression_gain"},
		{"client error", "HTTP/2 404 Not Found\r\nvary: accept\r\n\r\n" + long, CommandHint{HTTPHeaders: true}, "http_status_preserved"},
		{"no status line", long, CommandHint{HTTPHeaders: true}, "http_status_preserved"},
		{"unreadable status", "HTTP/2 abc\r\n\r\n" + long, CommandHint{HTTPHeaders: true}, "http_status_preserved"},
	} {
		out, ok, reason := compressHTTPFetch([]byte(tc.in), tc.hint)
		if ok || string(out) != tc.in || reason != tc.cause {
			t.Errorf("%s: ok=%v reason=%q (want raw, %q)", tc.name, ok, reason, tc.cause)
		}
	}
	res := CompressCommandOutputHint([]byte("\x1b[2Jscreen\n"+long), FormatHTTPFetch, 0, CommandHint{})
	if res.Applied {
		t.Error("an escape sequence was compacted")
	}
	// A failed transfer is not cut, and still shows no credential.
	failed := fetchResponse("200", long)
	res = CompressCommandOutputHint([]byte(failed), FormatHTTPFetch, 22, CommandHint{HTTPHeaders: true})
	if !res.Applied || res.Reason != HTTPSecretsReason || strings.Contains(string(res.Output), fetchSecretValue) ||
		!strings.Contains(string(res.Output), long) || len(res.Output) < len(failed)-200 {
		t.Errorf("a failed transfer: applied=%v reason=%q, %d of %d bytes", res.Applied, res.Reason, len(res.Output), len(failed))
	}
}

// TestHTTPFetchRawRedacted: a response kept whole (short, an error status)
// still loses every credential value, and nothing else.
func TestHTTPFetchRawRedacted(t *testing.T) {
	long := strings.Repeat("a line of the body\n", 300)
	for _, tc := range []struct{ name, in string }{
		{"short", fetchResponse("200", "ok\n")},
		{"client error", fetchResponse("404 Not Found", long)},
		{"server error", fetchResponse("503", long)},
		{"redirect hop", "HTTP/1.1 302 Found\nset-cookie: s=" + fetchSecretValue + "\n\n" + fetchResponse("500", "boom\n")},
	} {
		out, ok, reason := compressHTTPFetch([]byte(tc.in), CommandHint{HTTPHeaders: true})
		text := string(out)
		if !ok || reason != HTTPSecretsReason || strings.Contains(text, fetchSecretValue) {
			t.Fatalf("%s: ok=%v reason=%q\n%s", tc.name, ok, reason, text)
		}
		want := strings.NewReplacer(
			"session="+fetchSecretValue+"; HttpOnly", "[redacted]",
			"s="+fetchSecretValue, "[redacted]",
			"Bearer "+fetchSecretValue, "[redacted]",
			"x-api-key: "+fetchSecretValue, "x-api-key: [redacted]",
		).Replace(tc.in)
		if text != want {
			t.Errorf("%s: more than the secrets changed:\n%q\nwant\n%q", tc.name, text, want)
		}
	}
	body := "token ghp_" + strings.Repeat("A", 36) + " in the body\n"
	out, ok, _ := compressHTTPFetch([]byte(body), CommandHint{})
	if !ok || string(out) != "token [redacted] in the body\n" {
		t.Errorf("body token: ok=%v %q", ok, out)
	}
}

func TestHTTPFetchElidesBase64AndSlimsMarkdown(t *testing.T) {
	blob := strings.Repeat("iVBORw0KGgoAAAANSUhEUgAA", 90) // 2160 bytes >= HTTPFetchMinBytes

	t.Run("markdown with headers and base64", func(t *testing.T) {
		body := strings.Join([]string{
			"# Release Notes",
			"[![build](https://img.shields.io/badge/build-pass-green)](https://ci.example.test)",
			"<!-- hidden maintainer note " + strings.Repeat("x", 150) + " -->",
			"",
			"",
			"",
			"# Release Notes",
			"",
			"![chart](data:image/png;base64," + blob + ")",
			"",
			"```go",
			"fmt.Println(\"kept verbatim\")",
			"```",
			strings.Repeat("Detailed changelog line for users.\n", 80),
		}, "\n")
		in := fetchResponse("200", body)
		out, ok, _ := compressHTTPFetch([]byte(in), CommandHint{HTTPHeaders: true})
		if !ok {
			t.Fatal("expected markdown fetch with headers and base64 to compact")
		}
		got := string(out)
		if strings.Contains(got, blob[:64]) || strings.Contains(got, "img.shields.io") || strings.Contains(got, "hidden maintainer note") || strings.Contains(got, fetchSecretValue) {
			t.Errorf("leaked base64, badge, comment, or secret:\n%s", got)
		}
		for _, want := range []string{"HTTP/2 200\n", "Authorization: [redacted]\n", "# Release Notes\n", "[base64 image/png,"} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in:\n%s", want, got)
			}
		}
	})

	t.Run("json with base64 preserves surrounding json", func(t *testing.T) {
		body := `{"title":"Capture","status":"ok","image":"data:image/png;base64,` + blob + `"}`
		out, ok, _ := compressHTTPFetch([]byte(body), CommandHint{})
		if !ok {
			t.Fatal("expected JSON fetch with base64 to compact")
		}
		got := string(out)
		if strings.Contains(got, blob[:64]) {
			t.Errorf("base64 blob leaked:\n%s", got)
		}
		for _, want := range []string{`"title":"Capture"`, `"status":"ok"`, "[base64 image/png,"} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in:\n%s", want, got)
			}
		}
	})
}

func TestHTTPFetchLargeBodyCapsSingleDangerLine(t *testing.T) {
	longDanger := "error: bundle failure " + strings.Repeat("é", 260) + "\n"
	large := strings.Repeat("ok line\n", 5000) + longDanger + strings.Repeat("ok line\n", 5000)
	if len(large) < fetchDangerCapBytes {
		t.Fatalf("fixture too small: %d", len(large))
	}
	out, ok, _ := compressHTTPFetch([]byte(large), CommandHint{})
	if !ok {
		t.Fatal("expected large body with one long danger line to compact")
	}
	got := string(out)
	if !validUTF8(out) {
		t.Fatal("output is not valid UTF-8")
	}
	if !strings.Contains(got, "error: bundle failure ") {
		t.Fatalf("danger line prefix missing:\n%s", got)
	}
	for _, line := range strings.Split(got, "\n") {
		if strings.HasPrefix(line, "error: bundle failure ") && len(line) > fetchDangerLineMax {
			t.Errorf("danger line length = %d, want <= %d", len(line), fetchDangerLineMax)
		}
	}
}

// The failure text of a one-line reply sits far from its start.
func TestHTTPFetchKeepsTheFailureInOneLongLine(t *testing.T) {
	pad := strings.Repeat(`{"id":1,"v":"abcdefgh"},`, 1800)
	for name, in := range map[string]string{
		"only word":            pad + `{"message":"fatal: undefined symbol foo"},` + pad,
		"after a harmless one": `{"n":1,` + strings.Repeat(" ", 600) + `"errors":0,` + pad + `{"message":"fatal: undefined symbol foo"},` + pad,
	} {
		out, ok, _ := compressHTTPFetch([]byte(in), CommandHint{})
		if !ok || !strings.Contains(string(out), "fatal: undefined symbol foo") || len(out) > 3000 {
			t.Errorf("%s: applied=%v, %d bytes, failure text missing or view too long", name, ok, len(out))
		}
	}
}
