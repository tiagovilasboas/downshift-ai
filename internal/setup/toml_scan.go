// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"errors"
	"strconv"
	"strings"
)

// A minimal TOML splitter (internal/ is standard library only). It does not
// validate values; it only finds where each table header, key/value statement,
// comment and blank line starts and ends, so text can be moved byte for byte.

type tomlKind int

const (
	tomlBlank tomlKind = iota
	tomlComment
	tomlHeader
	tomlKeyValue
)

// tomlUnit is one logical line, newline included; a multi-line string, array
// or inline table stays in one unit. path is the dotted key of a header.
type tomlUnit struct {
	kind tomlKind
	text string
	path []string
}

var errTOML = errors.New("cannot parse the TOML inside the downshift markers; fix or remove them and rerun setup")

func splitTOML(text string) ([]tomlUnit, error) {
	var units []tomlUnit
	for text != "" {
		n, err := tomlStatementEnd(text)
		if err != nil {
			return nil, err
		}
		u := tomlUnit{kind: tomlKeyValue, text: text[:n]}
		switch t := strings.TrimSpace(u.text); {
		case t == "":
			u.kind = tomlBlank
		case t[0] == '#':
			u.kind = tomlComment
		case t[0] == '[':
			u.kind = tomlHeader
			if u.path, err = tomlHeaderPath(t); err != nil {
				return nil, err
			}
		}
		units = append(units, u)
		text = text[n:]
	}
	return units, nil
}

// tomlStatementEnd returns the length of the first logical line of text.
func tomlStatementEnd(text string) (int, error) {
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '"', '\'':
			n, err := tomlStringLen(text[i:])
			if err != nil {
				return 0, err
			}
			i += n - 1
		case '#':
			if nl := strings.IndexByte(text[i:], '\n'); nl >= 0 {
				i += nl - 1
			} else {
				i = len(text)
			}
		case '[', '{':
			depth++
		case ']', '}':
			if depth--; depth < 0 {
				return 0, errTOML
			}
		case '\n':
			if depth == 0 {
				return i + 1, nil
			}
		}
	}
	if depth != 0 {
		return 0, errTOML
	}
	return len(text), nil
}

// tomlStringLen returns the length of the string that opens text.
func tomlStringLen(text string) (int, error) {
	q := text[:1]
	multi := strings.HasPrefix(text, q+q+q)
	if multi {
		q += q + q
	}
	for i := len(q); i < len(text); i++ {
		switch {
		case text[i] == '\\' && q[0] == '"':
			i++
		case strings.HasPrefix(text[i:], q):
			end := i + len(q)
			// """a""""" ends with two quotes that belong to the string.
			for multi && end < len(text) && text[end] == q[0] {
				end++
			}
			return end, nil
		case text[i] == '\n' && !multi:
			return 0, errTOML
		}
	}
	return 0, errTOML
}

// tomlHeaderPath parses "[a.'b'."c"]" or "[[...]]", with an optional comment.
func tomlHeaderPath(line string) ([]string, error) {
	closing := "]"
	rest := line[1:]
	if strings.HasPrefix(rest, "[") {
		closing, rest = "]]", rest[1:]
	}
	var path []string
	for {
		rest = strings.TrimLeft(rest, " \t")
		key, n := tomlKey(rest)
		if n == 0 {
			return nil, errTOML
		}
		path = append(path, key)
		rest = strings.TrimLeft(rest[n:], " \t")
		if !strings.HasPrefix(rest, ".") {
			break
		}
		rest = rest[1:]
	}
	tail, ok := strings.CutPrefix(rest, closing)
	if tail = strings.TrimSpace(tail); !ok || (tail != "" && tail[0] != '#') {
		return nil, errTOML
	}
	return path, nil
}

// tomlKey reads one bare or quoted key; n is 0 when there is none.
func tomlKey(s string) (key string, n int) {
	if s == "" {
		return "", 0
	}
	if s[0] == '"' || s[0] == '\'' {
		n, err := tomlStringLen(s)
		if err != nil {
			return "", 0
		}
		if s[0] == '\'' {
			return s[1 : n-1], n
		}
		if key, err = strconv.Unquote(s[:n]); err != nil {
			key = s[:n] // an escape Go lacks: not one of our names
		}
		return key, n
	}
	for n < len(s) && !strings.ContainsRune(" \t.]=", rune(s[n])) {
		n++
	}
	return s[:n], n
}
