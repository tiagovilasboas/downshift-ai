// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Trimming of what a cargo run prints around the facts a reader needs: the
// boilerplate a rustc error frame repeats, and the decoration of a failed test
// block. The raw output stays retrievable from CCR.
var (
	// A one-line frame note that says nothing about this site: clippy's lint
	// link and the "#[warn(...)] on by default" / "-D x implied by -D warnings"
	// origin of a lint.
	reCargoBoilerplate = lazyre.New("^\\s*= (?:help: for further information visit \\S+|note: `#\\[(?:warn|deny)\\([^`]*\\)\\]`.* on by default|note: `-D [^`]+` implied by `-D warnings`|help: to override `-D warnings` add `#\\[allow\\([^`]+\\)\\]`)$")
	// The "test X ... FAILED" line, the "---- X stdout ----" section header
	// and the panic line that names the thread.
	reCargoFailedTest    = lazyre.New(`^test (\S.*) \.\.\. FAILED$`)
	reCargoStdoutHeader  = lazyre.New(`^---- (\S.*) stdout ----$`)
	reCargoPanicThread   = lazyre.New(`^thread '(.*)'(?: \(\d+\))? panicked at `)
	reCargoFailureName   = lazyre.New(`^    (\S.*)$`)
	cargoBacktraceNoteRe = lazyre.New("^note: run with `RUST_BACKTRACE")
)

// trimCargoErrorFrame keeps an error frame as written: headline, locations,
// source lines, carets and labels. The one cut is a boilerplate note
// (reCargoBoilerplate) already printed by an earlier frame; seen records the
// ones printed. Each such note is one line, so nothing that continues it goes.
func trimCargoErrorFrame(frame []string, seen map[string]bool) []string {
	out := make([]string, 0, len(frame))
	for _, l := range frame {
		if reCargoBoilerplate.MatchString(l) {
			key := strings.TrimSpace(l)
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		out = append(out, l)
	}
	return out
}

// trimCargoFailedBody drops the decoration of a failing crate's block once the
// failing test's name is printed elsewhere in what stays: blank lines, the
// "failures:" captions, "test X ... FAILED" and "---- X stdout ----" when a
// section or panic line names X, the failure list when every name is in a
// section, and the RUST_BACKTRACE hint. Panic lines, assertion values, ignored
// tests and the "test result:" line stay as written.
func trimCargoFailedBody(body []string) []string {
	sections, threads := map[string]bool{}, map[string]bool{}
	for _, l := range body {
		if m := reCargoStdoutHeader.FindStringSubmatch(l); m != nil {
			sections[m[1]] = true
		}
		if m := reCargoPanicThread.FindStringSubmatch(l); m != nil {
			threads[m[1]] = true
		}
	}
	var out []string
	for i := 0; i < len(body); i++ {
		l := body[i]
		if l == "" || cargoBacktraceNoteRe.MatchString(l) {
			continue
		}
		if m := reCargoFailedTest.FindStringSubmatch(l); m != nil && sections[m[1]] {
			continue
		}
		if m := reCargoStdoutHeader.FindStringSubmatch(l); m != nil && threads[m[1]] {
			continue
		}
		if l == "failures:" {
			j := i + 1
			for j < len(body) && body[j] == "" {
				j++
			}
			if j < len(body) && strings.HasPrefix(body[j], "---- ") {
				continue
			}
			last, listed := j, 0
			allNamed := true
			for ; last < len(body); last++ {
				m := reCargoFailureName.FindStringSubmatch(body[last])
				if m == nil {
					break
				}
				listed++
				allNamed = allNamed && sections[m[1]]
			}
			if listed > 0 && allNamed {
				i = last - 1
				continue
			}
		}
		out = append(out, l)
	}
	return out
}
