// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

const (
	// fetchDangerBefore is what a cut failure line keeps in front of its word.
	fetchDangerBefore = 60
	// fetchDangerWindows is how many failure words of a one-line body are shown.
	fetchDangerWindows = 5
)

// dangerWindow cuts a line to fetchDangerLineMax bytes that hold the failure
// word at loc: the start of the line when the word is there, else the bytes
// around it behind "...".
func dangerWindow(line []byte, loc []int) []byte {
	if loc == nil || loc[1] <= fetchDangerLineMax {
		return line[:min(len(line), fetchDangerLineMax)]
	}
	start := max(0, loc[0]-fetchDangerBefore)
	for start < loc[0] && !utf8.RuneStart(line[start]) {
		start++
	}
	end := min(len(line), start+fetchDangerLineMax-len("..."))
	return append([]byte("..."), line[start:end]...)
}

// capFetchDangerLine is dangerWindow of a whole line, on rune boundaries.
func capFetchDangerLine(l string) string {
	if len(l) <= fetchDangerLineMax {
		return l
	}
	line := []byte(l)
	return string(bytes.ToValidUTF8(trimPartialRune(dangerWindow(line, reDangerWord.Get().FindIndex(line))), nil))
}

// capOnlyDangerLine is capFetchDangerLine for the one failure line of a body,
// as in JSON printed on one line: its first word may be a harmless
// `"errors":0`, so up to fetchDangerWindows words are shown.
func capOnlyDangerLine(l string) string {
	var out []string
	for len(out) < fetchDangerWindows {
		out = append(out, capFetchDangerLine(l))
		loc := reDangerWord.FindStringIndex(l)
		if loc == nil {
			break
		}
		shown := fetchDangerLineMax
		if loc[1] > fetchDangerLineMax {
			shown = max(0, loc[0]-fetchDangerBefore) + fetchDangerLineMax - len("...")
		}
		if shown >= len(l) || !reDangerWord.MatchString(l[shown:]) {
			break
		}
		l = l[shown:]
	}
	return strings.ToValidUTF8(strings.Join(out, "\n"), "")
}
