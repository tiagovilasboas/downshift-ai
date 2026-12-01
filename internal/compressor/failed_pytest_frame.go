// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Lines of one failure block of a failed pytest run that are cut or shortened
// without losing a fact: the assertion, the error and every file:line stay.

var (
	// rePytestErrType is the exception type that opens an E line: "ValueError: bad".
	rePytestErrType = lazyre.New(`^([A-Za-z_][A-Za-z0-9_.]*)(?::\s|$)`)
	// rePytestLocation is a file:line location with what follows it.
	rePytestLocation = lazyre.New(`^(\S+:\d+): ?(.*)$`)
)

// pytestDiffHints are E lines that only advise a pytest flag.
var pytestDiffHints = map[string]bool{"Use -v to get more diff": true, "Use -vv to get more diff": true}

// pytestFrame is what a failure block remembers between its lines.
type pytestFrame struct {
	// errType is the exception type the frame's first E line names.
	errType string
	sawErr  bool
	// errIndent is the spaces after the E of the frame's first E line.
	errIndent int
}

// errorLine returns the E line to keep, and false when it carries nothing:
// a blank E line, a flag hint, or a "where X = X" that explains nothing.
// next is the line after it ("" at the end).
func (f *pytestFrame) errorLine(l, next string) (string, bool) {
	text := strings.TrimSpace(l[1:])
	if text == "" || pytestDiffHints[text] || isPytestTautology(l, next) {
		return "", false
	}
	indent := len(l) - 1 - len(strings.TrimLeft(l[1:], " "))
	if !f.sawErr {
		f.sawErr, f.errIndent = true, indent
		if m := rePytestErrType.FindStringSubmatch(text); m != nil {
			f.errType = m[1]
		}
	}
	if f.errIndent > 1 && indent >= f.errIndent {
		// The frame's E lines move left together; a diff keeps its shape.
		l = "E " + l[1+f.errIndent:]
	}
	return strings.TrimSuffix(l, ", use -vv to show"), true
}

// pytestSourceLine drops the code indent of a "> source" line: it shows one
// line, so its column carries nothing.
func pytestSourceLine(l string) string {
	if code := strings.TrimLeft(l[1:], " "); code != "" {
		return "> " + code
	}
	return l
}

// location returns a file:line line without its trailing space, and without
// the exception type when the frame's first E line already names it.
func (f *pytestFrame) location(l string) string {
	l = strings.TrimRight(l, " ")
	if m := rePytestLocation.FindStringSubmatch(l); m != nil && (m[2] == "" || m[2] == f.errType) {
		l = m[1]
	}
	*f = pytestFrame{}
	return l
}

// isPytestTautology reports whether l is an assertion explanation whose two
// sides are the same text ("E    +  where Decimal('3') = Decimal('3')") and
// next does not explain it further (a deeper "+" line).
func isPytestTautology(l, next string) bool {
	body := strings.TrimLeft(l[1:], " ")
	rest, ok := strings.CutPrefix(body, "+")
	if !ok {
		return false
	}
	rest = strings.TrimLeft(rest, " ")
	if s, ok := strings.CutPrefix(rest, "where "); ok {
		rest = s
	} else if s, ok := strings.CutPrefix(rest, "and "); ok {
		rest = s
	} else {
		return false
	}
	rest = strings.TrimLeft(rest, " ")
	n := (len(rest) - 3) / 2
	if n <= 0 || len(rest) != 2*n+3 || rest[n:n+3] != " = " || rest[:n] != rest[n+3:] {
		return false
	}
	return pytestPlusIndent(next) <= pytestPlusIndent(l)
}

// pytestPlusIndent is the nesting of an explanation E line: the column of the
// word after its "+" ("E    +    where" is deeper than "E    +  where"), or -1.
func pytestPlusIndent(l string) int {
	body, ok := strings.CutPrefix(l, "E")
	if !ok {
		return -1
	}
	rest, ok := strings.CutPrefix(strings.TrimLeft(body, " "), "+")
	if !ok {
		return -1
	}
	return len(l) - len(strings.TrimLeft(rest, " "))
}

// outerFrameFacts cuts the source lines ("> ...") of an outer frame: its
// file:line (the call chain) and any E line (a chained exception) stay.
func outerFrameFacts(frame []string) []string {
	out := frame[:0]
	for _, l := range frame {
		if !rePytestSourceLine.MatchString(l) {
			out = append(out, l)
		}
	}
	return out
}

// pytestCapturedHeading shortens the captured-output ruler to its title:
// "-- Captured stdout call --".
func pytestCapturedHeading(l string) string {
	return "-- " + strings.Trim(l, "- ") + " --"
}
