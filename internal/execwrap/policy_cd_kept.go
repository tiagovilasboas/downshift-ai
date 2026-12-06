// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// cdPrefixDetail splits `cd <dir> && rest`. <dir> may be a plain safe word, a
// safe home-relative `~/...` path (no `..` traversal or unsafe bytes), or a
// single/double-quoted path without expansion, backslash escapes, or control
// bytes. Options (`cd -`, `cd -P`) and bare `cd ~` are refused.
func cdPrefixDetail(command string) (cdSeg, unquotedSeg, rest string, quoted, ok bool) {
	head, rest, found := strings.Cut(command, andSep)
	if !found {
		return "", "", "", false, false
	}
	rawSeg, unqSeg, q, segOK := safeCdSegment(head)
	if !segOK {
		return "", "", "", false, false
	}
	return rawSeg, unqSeg, strings.TrimLeft(rest, " "), q, true
}

// safeCdSegment reports whether seg is a safe `cd <dir>` command.
func safeCdSegment(seg string) (rawSeg, unquotedSeg string, quoted, ok bool) {
	trimmed := strings.Trim(seg, " ")
	cmd, argPart, found := strings.Cut(trimmed, " ")
	if !found || cmd != "cd" {
		return "", "", false, false
	}
	rawDir := strings.Trim(argPart, " ")
	if rawDir == "" {
		return "", "", false, false
	}
	dir, unq, q, dirOK := safeCdArg(rawDir)
	if !dirOK {
		return "", "", false, false
	}
	return "cd " + dir, "cd " + unq, q, true
}

// safeCdArg validates one cd target word: plain safe path, safe `~/sub` path,
// or safe quoted path without expansion or control bytes.
func safeCdArg(raw string) (dir, unquoted string, quoted, ok bool) {
	if raw == "" {
		return "", "", false, false
	}
	if !strings.HasPrefix(raw, "-") && !strings.ContainsRune(raw, ' ') && allSafe(raw) {
		return raw, raw, false, true
	}
	if strings.HasPrefix(raw, "~/") {
		sub := raw[2:]
		if sub == "" || strings.ContainsRune(sub, ' ') || !allSafe(sub) || hasDotDotSegment(sub) {
			return "", "", false, false
		}
		return raw, raw, false, true
	}
	words, bad := lexQuoted(raw)
	if bad >= 0 || len(words) != 1 || words[0].plain {
		return "", "", false, false
	}
	w := words[0]
	if w.text == "" || strings.HasPrefix(w.text, "-") || hasForbiddenKeptQuoteByte(w.text) {
		return "", "", false, false
	}
	return w.raw, w.text, true, true
}

func hasDotDotSegment(p string) bool {
	for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return true
		}
	}
	return false
}

// safeQuotedKeptSegment reports whether seg is a provably safe kept chain
// segment of `cd`, `echo`, or `printf`: zero `$`, backtick, backslash, or
// control/newline bytes in any word, and zero shell metacharacters outside
// quotes.
func safeQuotedKeptSegment(seg string) (rawSeg, unquotedSeg string, quoted, ok bool) {
	if r, u, q, ok := safeCdSegment(seg); ok {
		return r, u, q, true
	}
	trimmed := strings.Trim(seg, " ")
	words, bad := lexQuoted(trimmed)
	if bad >= 0 || len(words) < 2 || !words[0].plain {
		return "", "", false, false
	}
	for _, w := range words[1:] {
		if hasForbiddenKeptQuoteByte(w.text) {
			return "", "", false, false
		}
		if !w.plain {
			quoted = true
		}
	}
	switch words[0].text {
	case "echo":
		if !safeEchoArgs(words[1:]) {
			return "", "", false, false
		}
	case "printf":
		if !safePrintfArgs(words[1:]) {
			return "", "", false, false
		}
	default:
		return "", "", false, false
	}
	raws, texts := make([]string, len(words)), make([]string, len(words))
	for i, w := range words {
		raws[i], texts[i] = w.raw, w.text
	}
	return strings.Join(raws, " "), strings.Join(texts, " "), quoted, true
}

func hasForbiddenKeptQuoteByte(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == 0x7f || c == '$' || c == '`' || c == '\\' {
			return true
		}
	}
	return false
}

// safeEchoArgs refuses echo escape-interpretation options (-e, -E, -ne, ...)
// while allowing plain banners like "--- test ---" or optional -n.
func safeEchoArgs(words []shellWord) bool {
	for _, w := range words {
		if !strings.HasPrefix(w.text, "-") || len(w.text) < 2 {
			break
		}
		flags := w.text[1:]
		if strings.Trim(flags, "neE") != "" {
			break
		}
		if strings.ContainsAny(flags, "eE") {
			return false
		}
	}
	return true
}

// safePrintfArgs refuses any leading option (including bash's `printf -v VAR`
// variable assignment) and requires a non-empty format string.
func safePrintfArgs(words []shellWord) bool {
	return len(words) >= 1 && words[0].text != "" && !strings.HasPrefix(words[0].text, "-")
}
