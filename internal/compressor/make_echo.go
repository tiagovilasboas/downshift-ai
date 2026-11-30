// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// dropEchoedRecipes removes the command line make prints for an `echo X`
// recipe when the very next line is exactly X: the output repeats the command.
// A word of the echo may be wrapped in one pair of quotes (`echo "a b"` prints
// `a b`). Every other line is kept in order. It reports how many lines it cut.
func dropEchoedRecipes(lines []string) ([]string, int) {
	out := make([]string, 0, len(lines))
	dropped := 0
	for i, line := range lines {
		if i+1 < len(lines) && echoedBy(line, lines[i+1]) {
			dropped++
			continue
		}
		out = append(out, line)
	}
	return out, dropped
}

// echoedBy reports whether cmd is `echo X` and next is X.
func echoedBy(cmd, next string) bool {
	arg, ok := strings.CutPrefix(cmd, "echo ")
	if !ok || next == "" {
		return false
	}
	if n := len(arg); n >= 2 && (arg[0] == '"' || arg[0] == '\'') && arg[n-1] == arg[0] {
		arg = arg[1 : n-1]
	}
	return arg == next && !strings.ContainsAny(arg, "$`\\\"'")
}

// foldEchoedRecipes is the make fold for output with no test run in it: the
// echoed recipe lines go, everything else (errors, warnings, directory lines)
// stays byte for byte. It is for a zero exit only.
func foldEchoedRecipes(input []byte) Result {
	res := Result{Output: input, Format: FormatGoTestRuns, OriginalBytes: len(input), ReducedBytes: len(input)}
	switch {
	case len(input) == 0:
		res.Reason = "empty_input"
		return res
	case len(input) > MaxProcessableBytes:
		res.Reason = "input_exceeds_memory_bound"
		return res
	case input[len(input)-1] != 0x0a || bytes.IndexByte(input, 0) != -1 || bytes.IndexByte(input, 0x0d) != -1 || !utf8.Valid(input):
		res.Reason = "binary_or_invalid_utf8"
		return res
	}
	lines := strings.Split(strings.TrimSuffix(string(input), "\n"), "\n")
	kept, dropped := dropEchoedRecipes(lines)
	if dropped == 0 {
		res.Reason = "make_echo_none_dropped"
		return res
	}
	out := strings.Join(kept, "\n") + "\n"
	if len(out) >= len(input) {
		res.Reason = "no_compression_gain"
		return res
	}
	res.Applied = true
	res.Output = []byte(out)
	res.ReducedBytes = len(out)
	res.Reason = "dropped echoed recipe lines"
	return res
}
