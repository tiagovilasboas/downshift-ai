// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// shellSegments splits a command line into simple commands at unquoted ; & |
// newline and parentheses, each a list of words with quotes removed. < and >
// stand as their own words. Backslash is literal outside double quotes, so
// Windows paths survive; inside double quotes \" and \\ are unescaped.
func shellSegments(s string) [][]string {
	var segs [][]string
	var words []string
	var cur strings.Builder
	inWord, wordQuoted, quote := false, false, rune(0)
	flushWord := func() {
		if inWord {
			words = append(words, cur.String())
			cur.Reset()
			inWord = false
			wordQuoted = false
		}
	}
	for i := 0; i < len(s); {
		r, w := utf8.DecodeRuneInString(s[i:])
		if quote != 0 {
			if quote == '"' && r == '\\' && i+w < len(s) {
				next, nw := utf8.DecodeRuneInString(s[i+w:])
				if next == '"' || next == '\\' {
					cur.WriteRune(next)
					i += w + nw
					continue
				}
			}
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
			i += w
			continue
		}
		if r == '\'' || r == '"' {
			quote, inWord, wordQuoted = r, true, true
			i += w
			continue
		}
		if r == '&' && i+1 < len(s) && s[i+1] == '>' {
			flushWord()
			if i+2 < len(s) && s[i+2] == '>' {
				words = append(words, ">>")
				i += 3
			} else if i+2 < len(s) && s[i+2] == '|' {
				words = append(words, ">")
				i += 3
			} else {
				words = append(words, ">")
				i += 2
			}
			continue
		}
		switch {
		case strings.ContainsRune(";&|\n()", r):
			flushWord()
			if len(words) > 0 {
				segs = append(segs, words)
				words = nil
			}
			i += w
		case r == '<' || r == '>':
			if inWord && !wordQuoted && isAllDigits(cur.String()) {
				cur.Reset()
				inWord = false
			} else {
				flushWord()
			}
			op, step := readRedirectOp(s, i)
			words = append(words, op)
			i += step
		case unicode.IsSpace(r):
			flushWord()
			i += w
		default:
			cur.WriteRune(r)
			inWord = true
			i += w
		}
	}
	flushWord()
	if len(words) > 0 {
		segs = append(segs, words)
	}
	return segs
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func readRedirectOp(s string, i int) (string, int) {
	if s[i] == '>' {
		if i+1 < len(s) {
			if s[i+1] == '>' {
				return ">>", 2
			}
			if s[i+1] == '|' || s[i+1] == '&' {
				return ">", 2
			}
		}
		return ">", 1
	}
	if i+1 < len(s) {
		if s[i+1] == '<' {
			if i+2 < len(s) && s[i+2] == '<' {
				return "<<", 3
			}
			return "<<", 2
		}
		if s[i+1] == '&' {
			return ">", 2
		}
		if s[i+1] == '>' {
			return "<", 2
		}
	}
	return "<", 1
}
