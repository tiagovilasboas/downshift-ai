// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"regexp"
	"strings"
)

// The lines of a wget log that carry no fact an agent acts on: progress dots,
// connection chatter, the spider banner and the closing timer.
var reWgetNoise = regexp.MustCompile(`^(?:$| *\d+K [ .,]*.*\d[KMGs]$|Connecting to .+\.\.\. connected\.$|Reusing existing connection to \S+\.$|Resolving \S+ \([^)]*\)\.\.\. [0-9a-fA-F.:, ]+$|Spider mode enabled\. |FINISHED --|Total wall clock time: )`)

var (
	reWgetInvStart  = regexp.MustCompile(`^--[0-9: -]+--  (\S+)$`)
	reWgetInvStatus = regexp.MustCompile(`^HTTP request sent, awaiting response\.\.\. (\d+)`)
	reWgetInvLength = regexp.MustCompile(`^Length: (\S+)(?: \([^)]*\))?(?: (\[[^\]]+\]))?$`)
	reWgetInvSave   = regexp.MustCompile(`^Saving to: ['‘](.+)['’]$`)
	reWgetInvSaved  = regexp.MustCompile(`^[0-9: -]+ \([^)]*\) - ['‘](.+)['’] saved \[(\d+)`)
	reWgetInvError  = regexp.MustCompile(`^[0-9: -]+ (ERROR \d+: .*)$`)
	reWgetInvLoc    = regexp.MustCompile(`^Location: (\S+) \[following\]$`)
	reWgetInvFailed = regexp.MustCompile(`^(?:Resolving|Connecting to) .*\.\.\. (failed: .+)$`)
	reWgetInvNoHost = regexp.MustCompile(`^wget: unable to resolve host address ['‘](\S+)['’]$`)
	reWgetInvTotal  = regexp.MustCompile(`^(Downloaded: \d+ files?, .+) \([^)]*B/s\)$`)
)

// wgetDownloadInvariant: every URL, status code, redirect target, length,
// content type, file name, saved byte count and ERROR line of the log
// survives, and every other line that is not noise survives as printed.
func wgetDownloadInvariant(in, out []byte) []string {
	o := string(out)
	var lost []string
	need := func(l string, parts ...string) {
		for _, p := range parts {
			if p != "" && !strings.Contains(o, p) {
				lost = append(lost, l)
				return
			}
		}
	}
	for _, l := range splitLines(in) {
		var m []string
		switch {
		case reWgetNoise.MatchString(l):
		case reWgetInvStart.MatchString(l):
			need(l, reWgetInvStart.FindStringSubmatch(l)[1])
		case reWgetInvStatus.MatchString(l):
			need(l, reWgetInvStatus.FindStringSubmatch(l)[1])
		case reWgetInvLoc.MatchString(l):
			need(l, reWgetInvLoc.FindStringSubmatch(l)[1])
		case reWgetInvLength.MatchString(l):
			m = reWgetInvLength.FindStringSubmatch(l)
			need(l, m[1], m[2])
		case reWgetInvSave.MatchString(l):
			need(l, reWgetInvSave.FindStringSubmatch(l)[1])
		case reWgetInvSaved.MatchString(l):
			m = reWgetInvSaved.FindStringSubmatch(l)
			need(l, m[1], "["+m[2])
		case reWgetInvError.MatchString(l):
			need(l, reWgetInvError.FindStringSubmatch(l)[1])
		case reWgetInvFailed.MatchString(l):
			need(l, reWgetInvFailed.FindStringSubmatch(l)[1])
		case reWgetInvNoHost.MatchString(l):
			need(l, reWgetInvNoHost.FindStringSubmatch(l)[1], "resolve failed")
		case reWgetInvTotal.MatchString(l):
			need(l, reWgetInvTotal.FindStringSubmatch(l)[1])
		default:
			need(l, l)
		}
	}
	return lost
}
