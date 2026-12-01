// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

// pseudoRandom is n deterministic bytes that are not UTF-8 text.
func pseudoRandom(n int) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(7)).Read(b)
	return b
}

func sha16(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])[:16]
}

func TestCompressFetchBinary(t *testing.T) {
	random := pseudoRandom(64 << 10)
	gzip := append([]byte("\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\x03"), pseudoRandom(20000)...)
	png := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), pseudoRandom(20000)...)
	elf := append([]byte("\x7fELF\x02\x01\x01\x00"), pseudoRandom(20000)...)
	accents := []byte(strings.Repeat("Olá, café com açúcar, página em português.\n", 200))
	headers := "HTTP/1.1 200 OK\r\nContent-Type: image/png\r\nSet-Cookie: session=" + fetchSecretValue + "\r\n\r\n"
	cases := []struct {
		name    string
		in      []byte
		hint    CommandHint
		exit    int
		summary bool
		want    []string
	}{
		{"random bytes", random, CommandHint{}, 0, true, []string{"binary body not shown: 65536 bytes", "sha256 " + sha16(random), "type application/octet-stream"}},
		{"gzip magic", gzip, CommandHint{}, 0, true, []string{"bytes, sha256 " + sha16(gzip), "type application/x-gzip"}},
		{"png magic", png, CommandHint{}, 0, true, []string{"type image/png"}},
		{"elf magic", elf, CommandHint{}, 0, true, []string{"type application/x-elf"}},
		{"curl -i headers kept and redacted", append([]byte(headers), png...), CommandHint{HTTPHeaders: true}, 0, true,
			[]string{"HTTP/1.1 200 OK\nContent-Type: image/png\nSet-Cookie: [redacted]\n\n[downshift fetch: binary body not shown: " + strconv.Itoa(len(png)) + " bytes, sha256 " + sha16(png)}},
		{"error status stays raw", append([]byte("HTTP/1.1 404 Not Found\r\n\r\n"), png...), CommandHint{HTTPHeaders: true}, 0, false, nil},
		{"failed run stays raw", random, CommandHint{}, 18, false, nil},
		{"UTF-8 text with accents stays text", accents, CommandHint{}, 0, false, []string{"Olá, café"}},
		{"Latin-1 text is not binary", []byte(strings.Repeat("caf\xe9 com a\xe7\xfacar\n", 400)), CommandHint{}, 0, false, nil},
		{"empty body", nil, CommandHint{}, 0, false, nil},
		{"tiny binary body is not longer", []byte("\x00\x01\x02"), CommandHint{}, 0, false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := CompressCommandOutputHint(c.in, FormatHTTPFetch, c.exit, c.hint)
			got := string(r.Output)
			if summary := r.Reason == FetchBinaryReason; summary != c.summary {
				t.Fatalf("summary=%v, want %v (reason %q)\n%.300q", summary, c.summary, r.Reason, got)
			}
			if c.summary && (!r.Applied || strings.Count(got, "[downshift fetch:") != 1 || len(got) > 400) {
				t.Errorf("want one short summary line, got applied=%v:\n%q", r.Applied, got)
			}
			if c.summary && strings.Contains(got, fetchSecretValue) {
				t.Errorf("summary shows the cookie:\n%s", got)
			}
			if !c.summary && r.Applied && bytes.IndexByte(r.Output, 0) >= 0 {
				t.Errorf("binary bytes in a compacted text view")
			}
			for _, w := range c.want {
				if !strings.Contains(got, w) {
					t.Errorf("output lacks %q:\n%.400q", w, got)
				}
			}
		})
	}
}

// Every other format keeps binary output raw: the summary is the fetch
// families' exception only.
func TestCompressCommandOutput_BinaryStaysRawOutsideFetch(t *testing.T) {
	in := append([]byte("\x1f\x8b\x08\x00"), pseudoRandom(20000)...)
	for _, f := range []Format{FormatFileRead, FormatLs, FormatFind, FormatGrep, FormatGrepRows, FormatJSONPrune, FormatDockerLogs} {
		r := CompressCommandOutputHint(in, f, 0, CommandHint{Name: "a.bin"})
		if r.Applied || !bytes.Equal(r.Output, in) || r.Reason != "binary_or_invalid_utf8" {
			t.Errorf("%s: applied=%v reason=%q, want the binary output raw", f, r.Applied, r.Reason)
		}
	}
}

// A body streamed past the hold limit: the digest of its pieces matches the
// digest of the whole.
func TestFetchDigest_Streamed(t *testing.T) {
	body := pseudoRandom(100000)
	d, ok := NewFetchDigest(body[:30000], CommandHint{})
	if !ok {
		t.Fatal("binary head not taken")
	}
	d.Write(body[30000:70000])
	d.Write(body[70000:])
	want := "[downshift fetch: binary body not shown: 100000 bytes, sha256 " + sha16(body) + ", type application/octet-stream]\n"
	if got := string(d.View()); got != want {
		t.Errorf("view\n got %q\nwant %q", got, want)
	}
	if _, ok := NewFetchDigest([]byte(strings.Repeat("plain text é\n", 1000)), CommandHint{}); ok {
		t.Error("a text head started a digest")
	}
}

// A UTF-8 rune cut by the binary window is not read as invalid UTF-8.
func TestFetchBinaryBody_RuneAtWindowEdge(t *testing.T) {
	body := []byte(strings.Repeat("a", fetchBinaryWindow-1) + "é" + strings.Repeat("b", 100))
	if fetchBinaryBody(body) {
		t.Error("text with a rune across the window edge read as binary")
	}
}
