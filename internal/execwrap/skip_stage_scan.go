// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// stageScan is what one pass over a refused command found: the forms the
// policy refuses wherever they stand. Everything is read outside quotes,
// except an expansion (the shell expands it inside double quotes too) and a
// newline (no quote may hold one).
type stageScan struct {
	heredoc, subst, newline, redirect, variable bool
	background, orList, glob, tilde, caret      bool
}

// acceptedRedirects are the redirects a shape already takes as written: the
// stderr merge and the /dev/null discards. They are not a refusal.
var acceptedRedirects = []string{"2>&1", "2>/dev/null", "2> /dev/null", "&>/dev/null", ">/dev/null"}

// scanStage walks command once, tracking quotes.
func scanStage(c string) stageScan {
	var s stageScan
	var quote byte
	for i := 0; i < len(c); i++ {
		b, next := c[i], byteAt(c, i+1)
		switch {
		case b == '\n' || b == '\r':
			s.newline = true
		case b == '\\' && quote != '\'':
			i++
		case quote != 0:
			if b == quote {
				quote = 0
			} else if quote == '"' {
				s.expansion(b, next)
			}
		case b == '\'' || b == '"':
			quote = b
		case b == '`' || b == '$':
			s.expansion(b, next)
		case (b == '<' || b == '>') && next == '(':
			s.subst = true
		case b == '<' && next == '<':
			s.heredoc = true
			i++
		case acceptedRedirectLen(c, i) > 0:
			i += acceptedRedirectLen(c, i) - 1
		case b == '<' || b == '>' || b == '&' && next == '>':
			s.redirect = true
		case b == '|' && next == '|':
			s.orList = s.orList || !exitZeroRest(c[i+2:])
			i++
		case b == '&' && next == '&':
			i++
		case b == '&':
			s.background = true
		case strings.IndexByte("*?[]{}", b) >= 0:
			s.glob = true
		case b == '~':
			s.tilde = true
		case b == '^':
			s.caret = true
		}
	}
	return s
}

// expansion records a backtick or a dollar sign: a command substitution, or
// the variable any other dollar sign followed by a byte opens.
func (s *stageScan) expansion(b, next byte) {
	switch {
	case b == '`' || b == '$' && next == '(':
		s.subst = true
	case b == '$' && next != 0 && next != ' ' && next != '"':
		s.variable = true
	}
}

// acceptedRedirectLen is the length of the accepted redirect that starts a
// word at i, or 0.
func acceptedRedirectLen(c string, i int) int {
	if i > 0 && c[i-1] != ' ' {
		return 0
	}
	for _, r := range acceptedRedirects {
		if end := i + len(r); strings.HasPrefix(c[i:], r) && (end == len(c) || strings.IndexByte(" |;&)", c[end]) >= 0) {
			return len(r)
		}
	}
	return 0
}

// exitZeroRest reports the `|| true` or `|| :` that ends a command, which the
// quoted path accepts.
func exitZeroRest(rest string) bool {
	rest = strings.TrimSpace(rest)
	return rest == "true" || rest == ":"
}
