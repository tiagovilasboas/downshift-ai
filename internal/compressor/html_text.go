// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"html"
	"strings"
	"unicode"
)

// htmlSkipTags hold no text a reader of the page sees.
var htmlSkipTags = map[string]bool{
	"script": true, "style": true, "noscript": true, "template": true, "svg": true, "nav": true,
}

// htmlBlockTags start and end a line of the text view.
var htmlBlockTags = map[string]bool{
	"p": true, "div": true, "br": true, "tr": true, "section": true, "article": true,
	"header": true, "footer": true, "main": true, "aside": true,
	"ul": true, "ol": true, "dl": true, "dt": true, "dd": true, "table": true,
	"pre": true, "blockquote": true, "hr": true, "form": true, "figure": true,
	"figcaption": true, "body": true, "details": true, "summary": true,
}

// htmlTextWriter collects the lines of the text view of a page.
type htmlTextWriter struct {
	lines []string
	cur   strings.Builder
	space bool   // whitespace is pending before the next character
	href  string // target of the open link, written when it closes
}

func (w *htmlTextWriter) text(s string) {
	for _, r := range html.UnescapeString(s) {
		if unicode.IsSpace(r) {
			w.space = true
			continue
		}
		if w.space && w.cur.Len() > 0 {
			w.cur.WriteByte(' ')
		}
		w.space = false
		w.cur.WriteRune(r)
	}
}

// raw writes s as it is, after any pending space.
func (w *htmlTextWriter) raw(s string) {
	if w.space && w.cur.Len() > 0 {
		w.cur.WriteByte(' ')
	}
	w.space = false
	w.cur.WriteString(s)
}

// line ends the current line; a line with no text is dropped.
func (w *htmlTextWriter) line() {
	l := strings.TrimSpace(w.cur.String())
	if strings.Trim(l, "#- ") != "" {
		w.lines = append(w.lines, l)
	}
	w.cur.Reset()
	w.space = false
}

// danger keeps, each on its own line, the lines of a dropped block (script,
// style, nav, comment) that hold a danger word: a failure message never goes
// with the markup around it.
func (w *htmlTextWriter) danger(block string) {
	for _, l := range strings.Split(block, "\n") {
		if reDangerWord.MatchString(l) {
			w.line()
			w.lines = append(w.lines, strings.TrimSpace(l))
		}
	}
}

// tag applies one start or end tag to the view.
func (w *htmlTextWriter) tag(name, attrs string, closing bool) {
	switch {
	case len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '6':
		w.line()
		if !closing {
			w.cur.WriteString(strings.Repeat("#", int(name[1]-'0')) + " ")
		}
	case name == "li":
		w.line()
		if !closing {
			w.cur.WriteString("- ")
		}
	case name == "a" && closing && w.href != "":
		w.cur.WriteString("](" + w.href + ")")
		w.href = ""
	case name == "a" && !closing:
		if w.href != "" {
			w.tag("a", "", true)
		}
		if href := htmlAttr(attrs, "href"); htmlLinkTarget(href) {
			w.href = href
			w.raw("[")
		}
	case name == "td" || name == "th":
		w.space = true
	case htmlBlockTags[name]:
		w.line()
	}
}

// htmlText is the text view of a page: its title, then its text one block per
// line, headings as "#" lines, list items as "- " lines and links as
// [text](target). Scripts, styles, comments and every other tag are dropped.
func htmlText(s string) string {
	low := lowerASCII(s)
	var w htmlTextWriter
	for i := 0; i < len(s); {
		lt := strings.IndexByte(s[i:], '<')
		if lt < 0 {
			w.text(s[i:])
			break
		}
		w.text(s[i : i+lt])
		i += lt
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				w.danger(s[i+4:])
				break
			}
			w.danger(s[i+4 : i+4+end])
			i += 4 + end + 3
			continue
		}
		if i+1 >= len(s) || !htmlTagStart(s[i+1]) {
			w.text("<")
			i++
			continue
		}
		end := htmlTagEnd(s, i)
		if end < 0 {
			w.text(s[i:])
			break
		}
		name, attrs, closing := htmlTagName(low[i+1:end], s[i+1:end])
		i = end + 1
		if closing || name == "" {
			w.tag(name, "", closing)
			continue
		}
		if htmlSkipTags[name] || name == "title" {
			stop := strings.Index(low[i:], "</"+name)
			if stop < 0 {
				stop = len(s) - i
			}
			if name == "title" {
				w.line()
				w.text("title: " + s[i:i+stop])
				w.line()
			} else {
				w.danger(s[i : i+stop])
			}
			i += stop
			continue
		}
		w.tag(name, attrs, false)
	}
	w.line()
	return strings.Join(w.lines, "\n") + "\n"
}

// htmlLinkTarget reports whether href is worth printing after a link's text:
// not empty, not a fragment, and not a script or inline-data scheme (whose
// value is code or a payload, not a place to go).
func htmlLinkTarget(href string) bool {
	if href == "" || strings.HasPrefix(href, "#") {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(href))
	for _, scheme := range []string{"javascript:", "vbscript:", "data:"} {
		if strings.HasPrefix(lower, scheme) {
			return false
		}
	}
	return true
}
