// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

type textPipeSpec struct {
	shortPlain   string
	shortCount   string
	shortValue   string
	longPlain    []string
	longCount    []string
	longValue    []string
	needSelector bool
}

var sortPipeSpec = textPipeSpec{
	shortPlain: "urnhVfbiCcgsMd",
	shortValue: "kt",
	longPlain: []string{
		"unique", "reverse", "numeric-sort", "human-numeric-sort",
		"version-sort", "ignore-case", "ignore-leading-blanks",
		"ignore-nonprinting", "check", "stable",
		"general-numeric-sort", "month-sort", "dictionary-order",
	},
	longValue: []string{"key", "field-separator"},
}

var uniqPipeSpec = textPipeSpec{
	shortPlain: "cdui",
	shortCount: "wsf",
	longPlain:  []string{"count", "repeated", "unique", "ignore-case"},
	longCount:  []string{"check-chars", "skip-chars", "skip-fields"},
}

var wcPipeSpec = textPipeSpec{
	shortPlain: "lwcmL",
	longPlain:  []string{"lines", "words", "bytes", "chars", "max-line-length"},
}

var cutPipeSpec = textPipeSpec{
	shortPlain:   "s",
	shortValue:   "dfcb",
	longPlain:    []string{"complement", "only-delimited"},
	longValue:    []string{"delimiter", "fields", "characters", "bytes", "output-delimiter"},
	needSelector: true,
}

var catPipeSpec = textPipeSpec{
	shortPlain: "nbsvetAETu",
	longPlain: []string{
		"number", "number-nonblank", "squeeze-blank",
		"show-all", "show-ends", "show-tabs", "show-nonprinting",
	},
}

var trLongFlags = map[string]string{
	"complement":      "c",
	"delete":          "d",
	"squeeze-repeats": "s",
	"truncate-set1":   "t",
}

// validTextPipeSpec reports whether prog + args is a safe stdin-only text
// filter (`sort`, `uniq`, `wc`, `cut`, `cat`, or `tr`).
// Line-selecting (`sed -n`) and line-numbering (`nl`) stages depend on the
// producer's exact line numbers, so rewriting only the producer would feed them
// folded/truncated output and break their line numbers or drop markers.
// Positional file operands and file/process/memory flags (-o, --output,
// --files0-from, --compress-program, -S/--buffer-size, ...) are strictly refused.
func validTextPipeSpec(prog string, args []string) bool {
	switch prog {
	case "sort":
		return validTextFilterArgs(args, sortPipeSpec)
	case "uniq":
		return validTextFilterArgs(args, uniqPipeSpec)
	case "wc":
		return validTextFilterArgs(args, wcPipeSpec)
	case "cut":
		return validTextFilterArgs(args, cutPipeSpec)
	case "cat":
		return validTextFilterArgs(args, catPipeSpec)
	case "tr":
		return validTrPipeArgs(args)
	default:
		return false
	}
}

// validTrPipeArgs validates `tr [OPTION]... SET1 [SET2]`, which always reads
// stdin and writes stdout. Only read-only translation/squeeze/delete flags and
// 1-2 non-empty literal set operands (matching -d/-s arity) are accepted.
func validTrPipeArgs(args []string) bool {
	del, squeeze, endOpts := false, false, false
	operands := 0
	for _, a := range args {
		if endOpts {
			if a == "" {
				return false
			}
			operands++
			continue
		}
		switch {
		case a == "--":
			endOpts = true
		case a == "-":
			operands++
		case strings.HasPrefix(a, "--"):
			flag, ok := trLongFlags[a[2:]]
			if !ok {
				return false
			}
			del = del || flag == "d"
			squeeze = squeeze || flag == "s"
		case strings.HasPrefix(a, "-"):
			if operands > 0 || len(a) < 2 {
				return false
			}
			for j := 1; j < len(a); j++ {
				switch a[j] {
				case 'c', 'C', 't':
				case 'd':
					del = true
				case 's':
					squeeze = true
				default:
					return false
				}
			}
		default:
			if a == "" {
				return false
			}
			operands++
		}
	}
	switch {
	case del && !squeeze:
		return operands == 1
	case squeeze && !del:
		return operands == 1 || operands == 2
	default:
		return operands == 2
	}
}

func validTextFilterArgs(args []string, spec textPipeSpec) bool {
	hasSelector := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-" || a == "--":
			return false
		case strings.HasPrefix(a, "--"):
			nextIdx, sel, ok := parseTextLongFlag(a, args, i, spec)
			if !ok {
				return false
			}
			hasSelector = hasSelector || sel
			i = nextIdx
		case strings.HasPrefix(a, "-"):
			nextIdx, sel, ok := parseTextShortFlags(a[1:], args, i, spec)
			if !ok {
				return false
			}
			hasSelector = hasSelector || sel
			i = nextIdx
		default:
			// Positional file operands are strictly refused for stdin-only filters.
			return false
		}
	}
	return !spec.needSelector || hasSelector
}

func parseTextLongFlag(a string, args []string, idx int, spec textPipeSpec) (nextIdx int, selector, ok bool) {
	name, val, hasVal := strings.Cut(a[2:], "=")
	switch {
	case inList(spec.longPlain, name):
		if name == "check" && hasVal {
			return idx, false, val == "quiet" || val == "silent" || val == "diagnose-first"
		}
		return idx, false, !hasVal
	case inList(spec.longCount, name):
		if !hasVal {
			if idx+1 >= len(args) {
				return idx, false, false
			}
			val = args[idx+1]
			idx++
		}
		return idx, false, count(val)
	case inList(spec.longValue, name):
		if !hasVal {
			if idx+1 >= len(args) {
				return idx, false, false
			}
			val = args[idx+1]
			idx++
		}
		if val == "" && name != "delimiter" && name != "output-delimiter" {
			return idx, false, false
		}
		sel := name == "fields" || name == "characters" || name == "bytes"
		return idx, sel, true
	default:
		return idx, false, false
	}
}

func parseTextShortFlags(cluster string, args []string, idx int, spec textPipeSpec) (nextIdx int, selector, ok bool) {
	if cluster == "" {
		return idx, false, false
	}
	for j := 0; j < len(cluster); j++ {
		c := cluster[j]
		switch {
		case strings.IndexByte(spec.shortPlain, c) >= 0:
		case strings.IndexByte(spec.shortCount, c) >= 0:
			if j+1 < len(cluster) {
				return idx, false, count(cluster[j+1:])
			}
			if idx+1 >= len(args) || !count(args[idx+1]) {
				return idx, false, false
			}
			return idx + 1, false, true
		case strings.IndexByte(spec.shortValue, c) >= 0:
			var val string
			if j+1 < len(cluster) {
				val = cluster[j+1:]
				nextIdx = idx
			} else {
				if idx+1 >= len(args) {
					return idx, false, false
				}
				val = args[idx+1]
				nextIdx = idx + 1
			}
			if val == "" && c != 'd' {
				return idx, false, false
			}
			sel := c == 'f' || c == 'c' || c == 'b'
			return nextIdx, sel, true
		default:
			return idx, false, false
		}
	}
	return idx, false, true
}
