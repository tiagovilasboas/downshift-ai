// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// IsWrapped reports whether command is already a `downshift compact` call (the
// shell rewrite's form, a direct call, or a chain with one wrapped segment).
// Its output went through the wrapper, so nothing should compact it again.
func IsWrapped(command string) bool {
	s := strings.TrimSpace(command)
	if s == "" {
		return false
	}
	wrapped := false
	walkCommandSegments(s, func(seg string) string {
		if _, ok := unwrapSegment(seg); ok {
			wrapped = true
		}
		return seg
	})
	return wrapped
}

// UnwrapCommand unwraps each wrapped segment in command individually while
// preserving all other segments, separators, and leading NAME=value prefixes.
func UnwrapCommand(command string) string {
	s := strings.TrimSpace(command)
	if s == "" {
		return s
	}
	return walkCommandSegments(s, func(seg string) string {
		if out, ok := unwrapSegment(seg); ok {
			return out
		}
		return seg
	})
}

type segToken struct {
	word  string
	start int
	end   int
}

func scanSegTokens(seg string) []segToken {
	var toks []segToken
	var cur strings.Builder
	inWord, quote := false, rune(0)
	tokStart := 0
	flush := func(end int) {
		if inWord {
			toks = append(toks, segToken{word: cur.String(), start: tokStart, end: end})
			cur.Reset()
			inWord = false
		}
	}
	for i := 0; i < len(seg); {
		r, w := utf8.DecodeRuneInString(seg[i:])
		if quote != 0 {
			if quote == '"' && r == '\\' && i+w < len(seg) {
				next, nw := utf8.DecodeRuneInString(seg[i+w:])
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
		switch {
		case r == '\'' || r == '"':
			if !inWord {
				tokStart = i
				inWord = true
			}
			quote = r
			i += w
		case unicode.IsSpace(r):
			flush(i)
			i += w
		default:
			if !inWord {
				tokStart = i
				inWord = true
			}
			cur.WriteRune(r)
			i += w
		}
	}
	flush(len(seg))
	return toks
}

func unwrapSegment(seg string) (string, bool) {
	toks := scanSegTokens(seg)
	idx := 0
	for idx < len(toks) && isEnvPrefixWord(toks[idx].word) {
		idx++
	}
	envCount := idx
	if idx < len(toks) && toks[idx].word == "exec" {
		idx++
	}
	if idx+1 >= len(toks) {
		return seg, false
	}
	bin := toks[idx].word
	base := bin[strings.LastIndexAny(bin, `/\`)+1:]
	if strings.TrimSuffix(strings.ToLower(base), ".exe") != "downshift" {
		return seg, false
	}
	sub := toks[idx+1].word
	if sub != "compact" && sub != "compactor" && sub != "exec" {
		return seg, false
	}
	for k := idx + 2; k < len(toks); k++ {
		if toks[k].word == "--" {
			leadWS := seg[:toks[0].start]
			rest := strings.TrimLeft(seg[toks[k].end:], " \t")
			if envCount > 0 {
				envPart := seg[toks[0].start:toks[envCount-1].end]
				if rest == "" {
					return leadWS + envPart, true
				}
				return leadWS + envPart + " " + rest, true
			}
			return leadWS + rest, true
		}
	}
	return seg, true
}

func isEnvPrefixWord(w string) bool {
	i := strings.IndexByte(w, '=')
	return i > 0 && isEnvName(w[:i])
}

// walkCommandSegments splits s on unquoted ; & | newline ( ) without breaking
// redirects like &>, &>>, &>|, >&, >|, <& and applies fn to each segment.
func walkCommandSegments(s string, fn func(seg string) string) string {
	var out strings.Builder
	start := 0
	var quote rune
	for i := 0; i < len(s); {
		r, w := utf8.DecodeRuneInString(s[i:])
		if quote != 0 {
			if quote == '"' && r == '\\' && i+w < len(s) {
				next, nw := utf8.DecodeRuneInString(s[i+w:])
				if next == '"' || next == '\\' {
					i += w + nw
					continue
				}
			}
			if r == quote {
				quote = 0
			}
			i += w
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			i += w
			continue
		}
		if step := redirectSpan(s, i); step > 0 {
			i += step
			continue
		}
		if strings.ContainsRune(";&|\n()", r) {
			out.WriteString(fn(s[start:i]))
			sepEnd := i + w
			if (r == '&' || r == '|') && sepEnd < len(s) && s[sepEnd] == byte(r) {
				sepEnd++
			}
			out.WriteString(s[i:sepEnd])
			start = sepEnd
			i = sepEnd
			continue
		}
		i += w
	}
	out.WriteString(fn(s[start:]))
	return out.String()
}

// redirectSpan returns the byte length of a redirect operator starting at i in
// s when it contains & or | that must not split segments (&>, &>>, &>|, >|, >&, <&).
func redirectSpan(s string, i int) int {
	if i+1 >= len(s) {
		return 0
	}
	switch s[i] {
	case '&':
		if s[i+1] == '>' {
			if i+2 < len(s) && (s[i+2] == '>' || s[i+2] == '|') {
				return 3
			}
			return 2
		}
	case '>':
		if s[i+1] == '|' || s[i+1] == '&' {
			return 2
		}
	case '<':
		if s[i+1] == '&' {
			return 2
		}
	}
	return 0
}
