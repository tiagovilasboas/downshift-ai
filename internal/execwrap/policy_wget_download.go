// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// ════════════════════════════════════════════════════════════════════════════
// DOMAIN: downloading a URL to a file — wget URL, -O FILE, -P DIR, -r, --spider
// ════════════════════════════════════════════════════════════════════════════

// FamilyWgetDownload is wget saving plain GETs of http(s) URLs to files under
// the working directory. wget logs every transfer to stderr; the family's
// compressor (compressor.FormatWgetDownload) reads that log. Like the fetch
// families, its raw output is never stored: a URL may carry a token.
const FamilyWgetDownload Family = "wget-download"

// wgetSwitches take no value. Every option not listed here or below (-i,
// --post-data, -e, --config, -o, -a, -b, --header, --user, -S, -x proxy ...)
// leaves the command as written.
var wgetSwitches = map[string]bool{
	"-q": true, "--quiet": true, "--spider": true, "-r": true, "--recursive": true,
	"-np": true, "--no-parent": true, "-nd": true, "--no-directories": true,
	"-nH": true, "--no-host-directories": true, "-N": true, "--timestamping": true,
	"-c": true, "--continue": true, "-nc": true, "--no-clobber": true,
}

// wgetNumberFlags take a whole number: recursion depth, timeout, tries.
var wgetNumberFlags = map[string]bool{"-l": true, "--level": true, "-T": true, "--timeout": true, "-t": true, "--tries": true}

// wgetPathFlags take the file or directory written to.
var wgetPathFlags = map[string]bool{"-O": true, "--output-document": true, "-P": true, "--directory-prefix": true}

// wgetDownload accepts the options above, each value as its own word or after
// `=` for a long option, and one or more http(s) URLs.
func wgetDownload(args []string) bool {
	urls := 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, value, inline := strings.Cut(a, "=")
		if inline && !strings.HasPrefix(a, "--") {
			name, inline = a, false
		}
		switch {
		case wgetSwitches[a]:
			continue
		case wgetNumberFlags[name] || wgetPathFlags[name]:
			if !inline {
				i++
				if i >= len(args) {
					return false
				}
				value = args[i]
			}
			if wgetNumberFlags[name] && !smallNumber(value) || wgetPathFlags[name] && !localOutputPath(value) {
				return false
			}
		case strings.HasPrefix(a, "-"):
			return false
		default:
			urls++
			if !plainHTTPURL(a) {
				return false
			}
		}
	}
	return urls > 0
}

// localOutputPath is a relative path that stays under the working directory:
// not standard output ("-"), not absolute, home-relative or drive-lettered, no
// ".." segment and no .git segment. Both separators count, so it holds on
// Windows too.
func localOutputPath(p string) bool {
	if p == "" || len(p) > 255 || strings.ContainsAny(p, ":~") || p[0] == '-' || p[0] == '/' || p[0] == '\\' {
		return false
	}
	for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." || strings.EqualFold(seg, ".git") {
			return false
		}
	}
	return true
}
