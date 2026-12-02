// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Stored digest of a failed pytest run. It prints only once CCR stored the
// raw output, so what it drops comes back with `downshift retrieve`. It starts
// from the failed-run rewrite and removes what another kept line repeats:
//   - the "_ test _" header of a run with one failure, which its FAILED line
//     names;
//   - the "> source" lines (the E line shows the values);
//   - the exception type after "file:line:" when the E line already names it
//     (an assert for AssertionError);
//   - the " - message" of a FAILED line when an E line says the same.
// Every FAILED and ERROR line, every E line and every file:line stay.

var (
	rePytestDigestHeader   = lazyre.New(`^_ .+ _$`)
	rePytestDigestLocation = lazyre.New(`^(\S+:\d+): (\w+(?:Error|Exception))$`)
	rePytestDigestFailed   = lazyre.New(`^(FAILED \S+) - (.+)$`)
)

func pytestFailedDigest(input []byte) ([]byte, bool) {
	r := CompressFailed(input, FormatPytest)
	if !r.Applied {
		return nil, false
	}
	lines := strings.Split(strings.TrimSuffix(string(r.Output), "\n"), "\n")
	var errs []string
	headers, failed := 0, 0
	for _, l := range lines {
		switch {
		case rePytestErrorLine.MatchString(l):
			if msg := strings.TrimSpace(strings.TrimPrefix(l, "E")); msg != "" {
				errs = append(errs, msg)
			}
		case rePytestDigestHeader.MatchString(l):
			headers++
		case strings.HasPrefix(l, "FAILED "):
			failed++
		}
	}
	if failed == 0 {
		return nil, false
	}
	var b strings.Builder
	for _, l := range lines {
		switch {
		case headers == 1 && rePytestDigestHeader.MatchString(l):
			continue
		case strings.HasPrefix(l, "> "):
			continue
		}
		if m := rePytestDigestLocation.FindStringSubmatch(l); m != nil && namesError(errs, m[2]) {
			l = m[1]
		} else if m := rePytestDigestFailed.FindStringSubmatch(l); m != nil && repeatsError(errs, m[2]) {
			l = m[1]
		}
		b.WriteString(l + "\n")
	}
	return []byte(b.String()), true
}

// namesError reports whether an E line already says the exception type.
func namesError(errs []string, typ string) bool {
	for _, e := range errs {
		if strings.HasPrefix(e, typ) || (typ == "AssertionError" && strings.HasPrefix(e, "assert ")) {
			return true
		}
	}
	return false
}

// repeatsError reports whether a FAILED line's message is an E line, whole or
// cut by pytest with "...".
func repeatsError(errs []string, msg string) bool {
	cut, short := strings.CutSuffix(msg, "...")
	for _, e := range errs {
		if e == msg || (short && cut != "" && strings.HasPrefix(e, cut)) {
			return true
		}
	}
	return false
}
