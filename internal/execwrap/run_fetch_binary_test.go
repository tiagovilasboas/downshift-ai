// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package execwrap

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// binaryBody writes n deterministic non-text bytes to a file and returns its
// path and the first 16 hex digits of its sha256.
func binaryBody(t *testing.T, n int) (string, string) {
	t.Helper()
	b := make([]byte, n)
	rand.New(rand.NewSource(11)).Read(b)
	p := filepath.Join(t.TempDir(), "body.bin")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(b)
	return p, hex.EncodeToString(s[:])[:16]
}

// A binary body of curl or wget -O - prints one summary line, below the hold
// limit and past it (the gate's digest), keeps the text the program wrote on
// stderr, and is never offered to the raw store.
func TestRun_FetchBinaryBodySummarised(t *testing.T) {
	const status = "HTTP request sent, awaiting response... 200 OK\n"
	cases := []struct {
		name, bin string
		argv      []string
		size      int
	}{
		{"curl -s held whole", "curl", []string{"curl", "-s", "https://example.test/a.bin"}, 100 << 10},
		{"curl -s past the hold limit", "curl", []string{"curl", "-s", "https://example.test/a.bin"}, 3 << 20},
		{"wget -O - past the hold limit", "wget", []string{"wget", "-O", "-", "https://example.test/a.bin"}, compressor.MaxProcessableBytes},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, sum := binaryBody(t, c.size)
			fakeBin(t, c.bin, "printf '"+strings.TrimSuffix(status, "\n")+"\\n' >&2; cat '"+p+"'; printf 'written to stdout\\n' >&2")
			var out, errb bytes.Buffer
			stored := false
			keep := func([]byte) (string, bool) { stored = true; return "id", true }
			r := Run(c.argv, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true, Keep: keep, KeepFailed: keep, Balanced: true})
			want := "[downshift fetch: binary body not shown: " + strconv.Itoa(c.size) + " bytes, sha256 " + sum + ", type application/octet-stream]\n"
			if !r.Compacted || !strings.HasPrefix(out.String(), want) {
				t.Fatalf("compacted=%v passthrough=%q, stdout %.300q, want it to start with %q", r.Compacted, r.Passthrough, out.String(), want)
			}
			if out.Len() > 300 {
				t.Errorf("stdout is %d bytes, want one summary line and the marker", out.Len())
			}
			if !strings.Contains(errb.String(), status) || !strings.Contains(errb.String(), "written to stdout") {
				t.Errorf("stderr text lost: %q", errb.String())
			}
			if stored {
				t.Error("a fetch response was offered to the raw store")
			}
		})
	}
}

// Past the hold limit a text body is capped as it streams: its first and
// last bytes, the first lines with a failure word (each cut short), a count
// of the rest, and no credential. Nothing is offered to the raw store.
func TestRun_FetchTextPastHoldLimitIsCapped(t *testing.T) {
	p := filepath.Join(t.TempDir(), "body.txt")
	filler := strings.Repeat("Olá, café com açúcar.\n", compressor.MaxProcessableBytes/20)
	body := "FIRST LINE of the page\n" + filler +
		"deploy failed: token ghp_" + strings.Repeat("a", 36) + " rejected\n" +
		strings.Repeat("warning: slow query "+strings.Repeat("x", 400)+"\n", 40) +
		filler[:4096] + "LAST LINE of the page\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeBin(t, "curl", "cat '"+p+"'")
	var out, errb bytes.Buffer
	stored := false
	keep := func([]byte) (string, bool) { stored = true; return "id", true }
	r := Run([]string{"curl", "-s", "https://example.test/a.txt"}, Options{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, Compact: true, Keep: keep, KeepFailed: keep, Balanced: true})
	got := out.String()
	if !r.Compacted || stored || len(got) > 12<<10 {
		t.Fatalf("compacted=%v stored=%v, %d of %d bytes", r.Compacted, stored, len(got), len(body))
	}
	for _, want := range []string{
		"FIRST LINE of the page\n", "LAST LINE of the page\n", "bytes cut ...]\n", "deploy failed: token [redacted] rejected\n",
		"[... 11 more lines with a failure word not shown ...]\n",
		"[downshift fetch: text/plain, " + strconv.Itoa(len(body)) + " bytes; ", "; not kept, rerun for all]\n", "original not kept]\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("view lacks %q", want)
		}
	}
	if strings.Contains(got, "ghp_") || strings.Contains(got, strings.Repeat("x", 300)) || !utf8.ValidString(got) {
		t.Errorf("view shows a token, a whole long line or broken UTF-8")
	}
}

// A response past the hold limit whose status is an error still prints whole.
func TestRun_FetchErrorPastHoldLimitStaysRaw(t *testing.T) {
	p := filepath.Join(t.TempDir(), "body.txt")
	body := "HTTP/1.1 500 Oops\r\ncontent-type: text/plain\r\n\r\n" + strings.Repeat("a line of the error page\n", compressor.MaxProcessableBytes/20)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeBin(t, "curl", "cat '"+p+"'")
	r, out, _ := run(t, []string{"curl", "-si", "https://example.test/a.txt"}, true)
	if r.Compacted || out != body {
		t.Fatalf("compacted=%v, stdout changed (%d of %d bytes)", r.Compacted, len(out), len(body))
	}
}

// Binary output of every family but the fetch families stays raw: the summary
// is their exception only.
func TestCompactOutputFor_BinaryStaysRawOutsideFetch(t *testing.T) {
	b := make([]byte, 64<<10)
	rand.New(rand.NewSource(3)).Read(b)
	data := append([]byte("\x1f\x8b\x08\x00"), b...)
	for family := range expectedFormats {
		if family == FamilyCurl || family == FamilyWget {
			continue
		}
		out, reason, _ := compactOutputFor(nil, 0, data, family, false)
		if reason == "" || out != nil && !bytes.Equal(out, data) {
			t.Errorf("%s: binary output compacted (reason %q)", family, reason)
		}
	}
	for _, family := range []Family{FamilyCurl, FamilyWget} {
		if _, reason, _ := compactOutputFor(nil, 0, data, family, false); reason != "" {
			t.Errorf("%s: binary body not summarised (reason %q)", family, reason)
		}
	}
}

// A non-fetch family whose binary output passes the hold limit is released raw.
func TestRun_NonFetchBinaryPastHoldLimitStaysRaw(t *testing.T) {
	p, _ := binaryBody(t, 3<<20)
	fakeBin(t, "go", "cat '"+p+"'")
	r, out, _ := run(t, []string{"go", "test", "./..."}, true)
	want, _ := os.ReadFile(p)
	if r.Compacted || out != string(want) {
		t.Fatalf("compacted=%v passthrough=%q, stdout changed (%d of %d bytes)", r.Compacted, r.Passthrough, len(out), len(want))
	}
}
