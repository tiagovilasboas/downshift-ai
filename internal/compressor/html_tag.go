// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"html"
	"strings"
	"unicode"
)

// htmlTagStart reports whether c after "<" opens a tag or a declaration.
func htmlTagStart(c byte) bool {
	return c == '/' || c == '!' || c == '?' || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// htmlTagEnd is the index of the ">" that ends the tag at s[i], skipping
// quoted attribute values; -1 when the tag never ends.
func htmlTagEnd(s string, i int) int {
	var quote byte
	for j := i + 1; j < len(s); j++ {
		switch c := s[j]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '>':
			return j
		}
	}
	// An unbalanced quote: the first ">" ends the tag.
	if j := strings.IndexByte(s[i:], '>'); j >= 0 {
		return i + j
	}
	return -1
}

// htmlTagName splits the inside of a tag (low is it in ASCII lower case) into
// its lower-case name, its attributes as written and whether it closes. A
// declaration (<!DOCTYPE>, <?xml?>) has no name.
func htmlTagName(low, orig string) (name, attrs string, closing bool) {
	if strings.HasPrefix(low, "/") {
		closing, low, orig = true, low[1:], orig[1:]
	}
	n := 0
	for n < len(low) && (('a' <= low[n] && low[n] <= 'z') || ('0' <= low[n] && low[n] <= '9')) {
		n++
	}
	return low[:n], orig[n:], closing
}

// htmlAttr is the value of attribute key (lower case) in attrs, or "".
func htmlAttr(attrs, key string) string {
	low := lowerASCII(attrs)
	for from := 0; ; {
		k := strings.Index(low[from:], key)
		if k < 0 {
			return ""
		}
		k += from
		from = k + len(key)
		if k > 0 && !unicode.IsSpace(rune(low[k-1])) {
			continue
		}
		rest := strings.TrimLeft(attrs[from:], " \t\r\n")
		if !strings.HasPrefix(rest, "=") {
			continue
		}
		rest = strings.TrimLeft(rest[1:], " \t\r\n")
		if rest != "" && (rest[0] == '"' || rest[0] == '\'') {
			v, _, _ := strings.Cut(rest[1:], rest[:1])
			return html.UnescapeString(strings.TrimSpace(v))
		}
		v, _, _ := strings.Cut(rest, " ")
		return html.UnescapeString(strings.TrimRight(v, "/>\t\r\n"))
	}
}

// lowerASCII lowers A-Z only, so every byte keeps its index.
func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}
