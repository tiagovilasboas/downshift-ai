// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strconv"
	"strings"
	"testing"
)

// feed writes body to a text digest in pieces of n bytes.
func feed(t *testing.T, body string, h CommandHint, n int) string {
	t.Helper()
	first := min(n, len(body))
	d, ok := NewFetchTextDigest([]byte(body[:first]), h)
	if !ok {
		t.Fatal("no text digest")
	}
	for i := first; i < len(body); i += n {
		d.Write([]byte(body[i:min(i+n, len(body))]))
	}
	return string(d.View())
}

func TestFetchTextDigest(t *testing.T) {
	filler := strings.Repeat("an ordinary line of the page\n", 4000)
	body := "<!doctype html>\nFIRST\n" + filler + "build failed at step 3\n" + filler + "LAST\n"
	want := feed(t, body, CommandHint{}, len(body))
	for _, n := range []int{1, 7, 4096} {
		if got := feed(t, body, CommandHint{}, n); got != want {
			t.Errorf("pieces of %d bytes give another view:\n%s", n, got)
		}
	}
	for _, s := range []string{
		"<!doctype html>\nFIRST\n", "LAST\n", "build failed at step 3\n", "bytes cut ...]\n",
		"[downshift fetch: text/html, " + strconv.Itoa(len(body)) + " bytes; ", "; not kept, rerun for all]\n",
	} {
		if !strings.Contains(want, s) {
			t.Errorf("view lacks %q:\n%s", s, want)
		}
	}
	if len(want) > 1500 {
		t.Errorf("view is %d bytes", len(want))
	}
}

// One line of megabytes (a minified bundle) is kept only by its start, and a
// failure word split between two pieces is still seen.
func TestFetchTextDigestLongLineAndSplitWord(t *testing.T) {
	body := strings.Repeat("a", 600) + "\n" + "var x=1;" + strings.Repeat("y", 5000) + "excep" + "tion(" + strings.Repeat("z", 200000) + "\nend of bundle\n"
	split := strings.Index(body, "tion(")
	d, ok := NewFetchTextDigest([]byte(body[:split]), CommandHint{})
	if !ok {
		t.Fatal("no text digest")
	}
	d.Write([]byte(body[split:]))
	got := string(d.View())
	if !strings.Contains(got, "\nvar x=1;"+strings.Repeat("y", fetchDangerLineMax-len("var x=1;"))+"\n") || strings.Contains(got, strings.Repeat("z", 300)) || len(got) > 2000 {
		t.Fatalf("view (%d bytes):\n%.600s", len(got), got)
	}
}

func TestFetchTextDigestHeadersAndRefusals(t *testing.T) {
	body := strings.Repeat("a line\n", 1000)
	got := feed(t, "HTTP/2 200\r\ncontent-type: text/plain\r\nset-cookie: sid=4f9a1c77e2b0\r\n\r\n"+body, CommandHint{HTTPHeaders: true}, 512)
	if !strings.HasPrefix(got, "HTTP/2 200\ncontent-type: text/plain\nset-cookie: [redacted]\n\n") || strings.Contains(got, "4f9a1c77e2b0") {
		t.Errorf("header view:\n%.300s", got)
	}
	for name, in := range map[string]struct {
		head string
		h    CommandHint
	}{
		"error status": {"HTTP/2 500\r\n\r\n" + body, CommandHint{HTTPHeaders: true}},
		"no status":    {body, CommandHint{HTTPHeaders: true}},
		"binary":       {"\x00\x01\x02" + body, CommandHint{}},
		"empty":        {"", CommandHint{}},
	} {
		if _, ok := NewFetchTextDigest([]byte(in.head), in.h); ok {
			t.Errorf("%s: got a text digest", name)
		}
	}
}

// A held body with more failure lines than fetchMaxDanger stays raw when it
// is small and is capped, with a count, when it is large.
func TestHTTPFetchManyDangerLines(t *testing.T) {
	line := "warning: slow query " + strings.Repeat("q", 300) + "\n"
	small := strings.Repeat("ok line\n", 300) + strings.Repeat(line, 40) + strings.Repeat("ok line\n", 300)
	if out, ok, reason := compressHTTPFetch([]byte(small), CommandHint{}); ok || string(out) != small || reason != "http_danger_lines_preserved" {
		t.Errorf("small body: ok=%v reason=%q", ok, reason)
	}
	large := strings.Repeat("ok line\n", 6000) + strings.Repeat(line, 40) + strings.Repeat("ok line\n", 6000)
	out, ok, _ := compressHTTPFetch([]byte(large), CommandHint{})
	got := string(out)
	if !ok || len(got) > 12<<10 || strings.Count(got, "warning: slow query") != fetchMaxDanger ||
		!strings.Contains(got, "[... 10 more lines with a failure word not shown ...]\n") || strings.Contains(got, strings.Repeat("q", fetchDangerLineMax)) {
		t.Fatalf("large body: ok=%v, %d bytes:\n%.400s", ok, len(got), got)
	}
}
