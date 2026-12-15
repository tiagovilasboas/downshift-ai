// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// Codes of GhJSONUse.
const (
	GhJSONRaw      = "raw"      // a --json result printed whole
	GhJSONFiltered = "filtered" // narrowed by --jq or --template, piped into a program or sent to a file
)

// ghJSONFilters are the gh options that narrow or reshape a --json result.
var ghJSONFilters = []string{"--jq", "-q", "--template", "-t"}

// passThroughStages print what they read, or its first or last lines.
var passThroughStages = map[string]bool{"cat": true, "head": true, "tail": true, "tee": true}

// GhJSONUse says how command prints a `gh ... --json` result: GhJSONRaw when
// any such call reaches the output unfiltered, GhJSONFiltered when every one is
// narrowed first, "" when there is none. A gh named through a variable or run
// inside a substitution is not seen.
func GhJSONUse(command string) string {
	segs := splitSegments(stripHeredoc(command))
	use, end := "", 0
	for i, seg := range segs {
		end += len(seg)
		next := ""
		if i+1 < len(segs) && command[end] == '|' {
			next = segs[i+1] // empty for ||
		}
		end++
		switch u := GhJSONOfArgv(strings.Fields(seg)); {
		case u == "":
		case u == GhJSONRaw && !narrowedByPipe(next):
			return GhJSONRaw
		default:
			use = GhJSONFiltered
		}
	}
	return use
}

// GhJSONOfArgv is GhJSONUse for an argv already split into words.
func GhJSONOfArgv(words []string) string {
	if _, base := segmentHead(words); base != "gh" {
		return ""
	}
	json, filtered := false, false
	for _, w := range words {
		json = json || optionIs(w, "--json")
		filtered = filtered || strings.HasPrefix(w, ">") || strings.HasPrefix(w, "1>")
		for _, f := range ghJSONFilters {
			filtered = filtered || optionIs(w, f)
		}
	}
	switch {
	case !json:
		return ""
	case filtered:
		return GhJSONFiltered
	}
	return GhJSONRaw
}

func optionIs(word, option string) bool {
	return word == option || strings.HasPrefix(word, option+"=")
}

// narrowedByPipe reports whether next, the stage a result is piped into, reads
// it rather than printing it on.
func narrowedByPipe(next string) bool {
	_, base := segmentHead(strings.Fields(next))
	return base != "" && !passThroughStages[base]
}
