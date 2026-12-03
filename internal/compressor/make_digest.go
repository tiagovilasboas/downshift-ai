// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// The stored digest of a successful make run (MakeSuccessDigest): used only
// once CCR kept the raw output and make exited 0. A clean build is mostly the
// recipe echoes and the tools' progress, which an agent does not need; it
// keeps every line that could be a problem and the last line, and counts the
// rest. The original is retrievable.

// makeProblemWords flag a line that must survive the digest (lower case). A
// recipe can fail inside an exit-0 run (a test runner that prints and goes on,
// a "-" prefixed command, a killed tool in a pipe), so the list leans wide.
var makeProblemWords = []string{
	"warn", "error", "fail", "panic", "fatal", "deprecat", "danger",
	"cannot", "denied", "undefined", "not found", "skip", "todo", "unable",
	"traceback", "exception", "not ok", "killed", "abort", "segfault",
	"segmentation", "no such file", "duplicate", "circular", "invalid",
	"unexpected", "missing",
}

// makeDirLine is make's own directory chatter, never a useful last line.
var makeDirLine = lazyre.New(`^g?make(\[\d+\])?: (Entering|Leaving) directory`)

// makeOwnLine is a message make itself prints ("make: Circular ...",
// "make[2]: [x] Error 1 (ignored)"); every one but the directory chatter is
// kept.
var makeOwnLine = lazyre.New(`^g?make(\[\d+\])?: `)

func makeProblemLine(line string) bool {
	if makeOwnLine.MatchString(line) && !makeDirLine.MatchString(line) {
		return true
	}
	l := strings.ToLower(line)
	for _, w := range makeProblemWords {
		if strings.Contains(l, w) {
			return true
		}
	}
	return false
}

// MakeSuccessDigest returns a count of the lines cut, the problem lines of a
// successful make run in order, and its last line. It reports false for
// empty input, or when nothing would be cut.
func MakeSuccessDigest(input []byte) ([]byte, bool) {
	lines := strings.Split(strings.TrimRight(string(input), "\r\n"), "\n")
	last := -1
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" && !makeDirLine.MatchString(lines[i]) {
			last = i
			break
		}
	}
	if last < 0 {
		return nil, false
	}
	var kept []string
	for i, l := range lines {
		if i == last || makeProblemLine(l) {
			kept = append(kept, strings.TrimRight(l, "\r"))
		}
	}
	cut := len(lines) - len(kept)
	if cut <= 0 {
		return nil, false
	}
	head := fmt.Sprintf("make ok, %d lines cut\n", cut)
	return []byte(head + strings.Join(kept, "\n") + "\n"), true
}
