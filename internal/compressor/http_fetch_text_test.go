// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strconv"
	"strings"
	"testing"
)

func TestHTMLText(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"title, headings and paragraphs",
			"<!DOCTYPE html><html><head><title> Orchard  Guide </title><meta charset=utf-8></head><body><h1>Orchard</h1><p>First   line\n of text.</p><h3>Notes</h3></body></html>",
			"title: Orchard Guide\n# Orchard\nFirst line of text.\n### Notes\n"},
		{"scripts, styles, comments and nav dropped",
			"<STYLE>p{color:red}</STYLE><script>var a = '<p>x</p>';</script><!-- hidden --><nav><a href=\"/x\">Home</a></nav><p>kept</p><noscript>enable js</noscript>",
			"kept\n"},
		{"danger lines of dropped blocks stay",
			"<p>a</p><script>\nvar x = 1;\n  console.error('the orchard failed');\n</script><!-- warning: stale cache -->\n<nav>error page</nav><p>b</p>",
			"a\nconsole.error('the orchard failed');\nwarning: stale cache\nerror page\nb\n"},
		{"links keep their target",
			"<p>see <a class=\"c\" href=\"/guide/ref-1\">the guide</a>, <A HREF='https://example.com/a?b=1&amp;c=2'>this</A> and <a href=\"#top\">top</a> <a href=\"javascript:void(0)\">js</a></p>",
			"see [the guide](/guide/ref-1), [this](https://example.com/a?b=1&c=2) and top js\n"},
		{"script and data schemes lose their target",
			"<p><a href=\" JavaScript:alert(1)\">a</a> <a href=\"VBScript:x\">b</a> <a href=\"data:text/html;base64,PGI+\">c</a></p>",
			"a b c\n"},
		{"lists and table cells",
			"<ul><li>one</li><li>two</li></ul><table><tr><td>a</td><td>b</td></tr></table>",
			"- one\n- two\na b\n"},
		{"entities and a lone angle bracket",
			"<p>a &lt; b &amp;&amp; c > d</p><p>x < y</p>",
			"a < b && c > d\nx < y\n"},
		{"a quoted > inside an attribute",
			"<p title=\"a > b\">text</p>",
			"text\n"},
		{"an unclosed script hides the rest",
			"<p>before</p><script>never shown",
			"before\n"},
		{"an unclosed comment ends the text",
			"<p>before</p><!-- never shown",
			"before\n"},
	} {
		if got := htmlText(tc.in); got != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, tc.want)
		}
	}
}

func TestSqueezeText(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"a  \t\nb\n", "a\nb\n"},
		{"a\n\n\n\n  b\r\n", "a\n\n  b\n"},
		{"  indented\n\tkept\n", "  indented\n\tkept\n"},
	} {
		if got := squeezeText(tc.in); got != tc.want {
			t.Errorf("squeezeText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// fetchPage is an invented HTML page of about size bytes.
func fetchPage(size int) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html><head><title>Orchard Field Guide</title>\n<style>.c{margin:0}</style>\n<script>window.state={k:'v'};</script></head>\n<body><nav><a href=\"/s1\">Section 1</a></nav>\n<h1>Orchard Field Guide</h1>\n")
	for i := 0; b.Len() < size; i++ {
		b.WriteString("<p class=\"body\">Lantern meadow ripple cobalt harbor quill ember thistle. <a href=\"/ref\">see more</a></p>\n")
	}
	b.WriteString("<footer>Invented guide, version 3.</footer></body></html>\n")
	return b.String()
}

func TestHTTPFetchTextBodies(t *testing.T) {
	page := fetchPage(40000)
	text := strings.Repeat("   A line of plain text with trailing blanks.      \n\n\n", 900)
	small := fetchPage(1850)
	for _, tc := range []struct {
		name, in  string
		hint      CommandHint
		want, not []string
		max       int
	}{
		{"html page", page, CommandHint{},
			[]string{"title: Orchard Field Guide\n# Orchard Field Guide\nLantern meadow", "[see more](/ref)", "Invented guide, version 3.\n",
				"[downshift fetch: text/html body, " + strconv.Itoa(len(page)) + " bytes; as text without scripts, styles, navigation and tags; ", " bytes of that text cut; not stored, run the command again for the whole response]\n"},
			[]string{"<p", "<script", "window.state", "margin", "Section 1"}, 1100},
		{"html page with headers", fetchResponse("200", page), CommandHint{HTTPHeaders: true},
			[]string{"HTTP/2 200\n", "set-cookie: [redacted]\n", "\n\ntitle: Orchard Field Guide\n", "text/html body, " + strconv.Itoa(len(page)) + " bytes"},
			[]string{fetchSecretValue, "<script"}, 1300},
		{"plain text", text, CommandHint{},
			[]string{"   A line of plain text with trailing blanks.\n\n   A line", "[downshift fetch: text/plain body, " + strconv.Itoa(len(text)) + " bytes; without trailing blanks and repeated blank lines; "},
			[]string{"blanks. ", "\n\n\n"}, 1100},
	} {
		out, ok, _ := compressHTTPFetch([]byte(tc.in), tc.hint)
		got := string(out)
		if !ok || len(out) > tc.max {
			t.Errorf("%s: ok=%v, %d bytes (max %d)\n%s", tc.name, ok, len(out), tc.max, got)
		}
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: view lacks %q:\n%s", tc.name, w, got)
			}
		}
		for _, n := range tc.not {
			if strings.Contains(got, n) {
				t.Errorf("%s: view keeps %q:\n%s", tc.name, n, got)
			}
		}
	}
	if out, ok, _ := compressHTTPFetch([]byte(small), CommandHint{}); ok || string(out) != small {
		t.Errorf("a small page was changed:\n%s", out)
	}
	withHeaders := fetchResponse("200", small)
	out, _, _ := compressHTTPFetch([]byte(withHeaders), CommandHint{HTTPHeaders: true})
	if !strings.HasSuffix(string(out), small) || strings.Contains(string(out), "[downshift fetch:") {
		t.Errorf("the body of a small page with headers was changed:\n%s", out)
	}
}

// A page whose cut stretch holds many danger lines is shown as its whole text.
func TestHTTPFetchHTMLDangerKeepsWholeText(t *testing.T) {
	var b strings.Builder
	b.WriteString("<html><head><script>var big = '" + strings.Repeat("x", 30000) + "';</script></head><body>\n")
	for range 40 {
		b.WriteString("<p>error: the orchard gate failed to open</p>\n")
	}
	b.WriteString("</body></html>\n")
	out, ok, _ := compressHTTPFetch([]byte(b.String()), CommandHint{})
	got := string(out)
	if !ok || strings.Count(got, "error: the orchard gate failed to open\n") != 40 || strings.Contains(got, "bytes of that text cut") || strings.Contains(got, "xxxx") {
		t.Errorf("ok=%v\n%s", ok, got)
	}
}
