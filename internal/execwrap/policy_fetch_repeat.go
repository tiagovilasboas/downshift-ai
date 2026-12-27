// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// RepeatableFetch reports whether argv, a curl or wget run (prog), is a plain
// read that is safe to send again: the forms fetchFamily wraps, plus request
// headers, a user agent and skipped certificate checks. Everything else is
// refused by not being listed: a body or a method but GET and HEAD, since the
// view tells the agent to rerun it, and -v, --trace or -D -, whose status line
// sits inside the text and would be cut with it. The hint says whether the
// response headers are printed.
func RepeatableFetch(prog string, argv []string) (compressor.CommandHint, bool) {
	if len(argv) < 2 {
		return compressor.CommandHint{}, false
	}
	plain := []string{prog}
	for i := 1; i < len(argv); i++ {
		a := argv[i]
		value, inline, isValue := fetchValueFlag(prog, a)
		switch {
		case isValue:
			if !inline {
				if i++; i >= len(argv) {
					return compressor.CommandHint{}, false
				}
				value = argv[i]
			}
			if overridesMethod(value) {
				return compressor.CommandHint{}, false
			}
			if rest := clusterBefore(prog, a); rest != "" {
				plain = append(plain, rest)
			}
		case prog == "curl" && (a == "-k" || a == "--insecure"), prog == "wget" && a == "--no-check-certificate":
		default:
			plain = append(plain, a)
		}
	}
	ok := prog == "curl" && curlReadOnly(plain[1:]) || prog == "wget" && wgetToStdout(plain[1:])
	return fetchHint(plain), ok
}

// fetchValueFlag reports whether a sets a request header or the user agent,
// with its value when it is written in the same word.
func fetchValueFlag(prog, a string) (value string, inline, ok bool) {
	for _, long := range []string{"--header", "--user-agent"} {
		if a == long {
			return "", false, true
		}
		if v, found := strings.CutPrefix(a, long+"="); found {
			return v, true, true
		}
	}
	if prog == "wget" {
		return "", false, a == "-U"
	}
	if len(a) < 2 || a[0] != '-' || a[1] == '-' {
		return "", false, false
	}
	at := strings.IndexAny(a, "HA")
	if at < 1 || !onlyFlags(a[1:at], curlShortFlags) {
		return "", false, false
	}
	return a[at+1:], at+1 < len(a), true
}

// clusterBefore is the part of a curl short cluster in front of its -H or -A
// ("-sS" of "-sSH"), or "" when there is none.
func clusterBefore(prog, a string) string {
	if at := strings.IndexAny(a, "HA"); prog == "curl" && !strings.HasPrefix(a, "--") && at > 1 {
		return a[:at]
	}
	return ""
}

// overridesMethod reports a header that makes a server treat a GET as a write
// (X-HTTP-Method-Override: DELETE), or one curl reads from a file (@file).
func overridesMethod(header string) bool {
	return strings.HasPrefix(header, "@") || strings.Contains(strings.ToLower(header), "method")
}
