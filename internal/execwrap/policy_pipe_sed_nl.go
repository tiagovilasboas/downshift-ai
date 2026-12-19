// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strconv"
	"strings"
)

// ValidSedPipeRange reports whether args is `-n <range>p` for stdin-only sed
// line selection (`A,Bp`, `A,$p`, or `Ap`) with bounded positive line numbers
// and zero file operands.
func ValidSedPipeRange(args []string) bool {
	if len(args) != 2 || args[0] != "-n" {
		return false
	}
	m := reSedRange.FindStringSubmatch(args[1])
	if m == nil {
		return false
	}
	from, err := strconv.Atoi(m[1])
	if err != nil || from < 1 || from > maxLineCount {
		return false
	}
	if m[2] != "" && m[2] != "$" {
		to, err := strconv.Atoi(m[2])
		if err != nil || to < from || to > maxLineCount {
			return false
		}
	}
	return true
}

// ValidNlPipeArgs reports whether args contains only safe stdin-only `nl`
// numbering flags and zero positional operands.
func ValidNlPipeArgs(args []string) bool {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) < 2 || a[0] != '-' || a[1] == '-' {
			return false
		}
		if a == "-p" {
			continue
		}
		val, nextIdx, ok := nlFlagValue(a, args, i)
		if !ok || !validNlFlag(a[1], val) {
			return false
		}
		i = nextIdx
	}
	return true
}

func nlFlagValue(a string, args []string, idx int) (val string, nextIdx int, ok bool) {
	if len(a) > 2 {
		return a[2:], idx, true
	}
	if idx+1 >= len(args) {
		return "", idx, false
	}
	return args[idx+1], idx + 1, true
}

func validNlFlag(flag byte, val string) bool {
	switch flag {
	case 'b':
		return val == "a" || val == "t" || val == "n"
	case 'n':
		return val == "ln" || val == "rn" || val == "rz"
	case 'w':
		return count(val) && strings.TrimLeft(val, "0") != ""
	case 'v', 'i':
		return count(val)
	case 's':
		return val != ""
	default:
		return false
	}
}
