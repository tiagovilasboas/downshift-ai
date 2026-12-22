// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"net/url"
	"path"
	"strings"
)

var ghApiReadBoolFlags = map[string]bool{
	"-i": true, "--include": true,
	"--paginate": true, "--slurp": true,
	"--silent": true, "--verbose": true,
	"--allow-escape-sequences": true,
}

var ghApiReadValueFlags = map[string]bool{
	"-q": true, "--jq": true,
	"-t": true, "--template": true,
	"-p": true, "--preview": true,
}

var ghApiReadValuePrefixes = []string{"-q=", "--jq=", "-t=", "--template=", "-p=", "--preview="}

// ghApiReadArgs reports whether a `gh api` invocation is a provably read-only
// REST GET request using an allowlist of safe flags and exactly one REST
// endpoint (fail-closed: rejects unknown flags, --cache, -H/--header,
// --hostname, non-GET methods, write/field/input/browser flags, GraphQL,
// full URLs, double-encoded paths, and multiple endpoints).
func ghApiReadArgs(argv []string) bool {
	if len(argv) < 3 || argv[0] != "gh" || argv[1] != "api" {
		return false
	}
	args := argv[2:]
	endpoints := 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			next, ok := allowGhApiFlag(args, i)
			if !ok {
				return false
			}
			i = next
			continue
		}
		if !isSafeGhApiEndpoint(a) {
			return false
		}
		endpoints++
		if endpoints > 1 {
			return false
		}
	}
	return endpoints == 1
}

func allowGhApiFlag(args []string, i int) (int, bool) {
	a := args[i]
	if ghApiReadBoolFlags[a] {
		return i, true
	}
	if ghApiReadValueFlags[a] {
		if i+1 >= len(args) {
			return i, false
		}
		return i + 1, true
	}
	for _, p := range ghApiReadValuePrefixes {
		if strings.HasPrefix(a, p) {
			return i, len(a) > len(p)
		}
	}
	if a == "-X" || a == "--method" {
		if i+1 >= len(args) || !strings.EqualFold(args[i+1], "GET") {
			return i, false
		}
		return i + 1, true
	}
	for _, p := range []string{"--method=", "-X="} {
		if val, ok := strings.CutPrefix(a, p); ok {
			return i, strings.EqualFold(val, "GET")
		}
	}
	if strings.HasPrefix(a, "-X") && len(a) > 2 {
		return i, strings.EqualFold(a[2:], "GET")
	}
	return i, false
}

func isSafeGhApiEndpoint(a string) bool {
	if a == "" || strings.Contains(a, "://") || strings.HasPrefix(a, "//") || strings.Contains(a, "\\") {
		return false
	}
	rawPath, _, _ := strings.Cut(a, "?")
	rawPath, _, _ = strings.Cut(rawPath, "#")
	decoded, err := url.PathUnescape(rawPath)
	if err != nil || strings.ContainsRune(decoded, '%') {
		return false
	}
	cleaned := path.Clean("/" + decoded)
	for _, seg := range strings.Split(cleaned, "/") {
		if strings.EqualFold(seg, "graphql") {
			return false
		}
	}
	return true
}
