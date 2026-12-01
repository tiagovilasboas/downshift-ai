// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// Shared reader of rustc/cargo diagnostics, used by cargo build, check, clippy
// and the warnings printed ahead of a cargo test run.
//
// Progress lines (Compiling, Checking, Finished, Running, Doc-tests,
// Downloaded, Blocking ...) go. A warning frame is replaced by its message,
// the count of times it appeared and up to three "--> file:line:col"
// locations; its "= note: #[warn(...)] on by default" line and the "generated
// N warnings" roll-up go with it. An error frame keeps its headline, its
// "--> file:line:col" locations, the text of its labels and its note and help
// lines; the source lines and underlines go (trimCargoErrorFrame). Any line
// this grammar does not know is kept as written.
var (
	reCargoDiagHeader   = lazyre.New(`^(error|warning)(?:\[[A-Za-z0-9]+\])?:\s+(.*)$`)
	reCargoDiagProgress = lazyre.New(`^\s*(?:Compiling|Checking|Finished|Running|Doc-tests|Downloaded|Downloading|Blocking|Updating|Fresh|Building|Installing|Adding|Removing|Locking|Packaging)\b`)
	reCargoDiagRollUp   = lazyre.New("^warning: `[^`]+`.*\\bgenerated\\s+\\d+\\s+warnings?\\b")
	reCargoDiagLocation = lazyre.New(`^\s*-->\s+(\S+:\d+:\d+)\s*$`)
	// A line that belongs to a rustc frame: indented, a gutter number, or the
	// "..." elision rustc prints between distant lines.
	reCargoDiagFrame = lazyre.New(`^(?:\s|\d|\.\.\.|(?:help|note): )`)
)

const cargoMaxLocations = 3

type cargoWarning struct {
	message string
	count   int
	locs    []string
	more    int
}

// cargoDiagnostics is what condenseCargoDiagnostics found.
type cargoDiagnostics struct {
	warnings []*cargoWarning // first-seen order
	warnN    int             // warning frames, repeated ones included
	errN     int             // error frames
	rest     []string        // error frames and unknown lines, verbatim, in order
	unknown  int             // lines in rest that no rule above knows
}

// warningLines renders the grouped warnings.
func (d *cargoDiagnostics) warningLines() []string {
	var out []string
	for _, w := range d.warnings {
		if w.count == 1 && len(w.locs) == 1 {
			// One warning at one place: one line in the compiler's own
			// file:line:col: warning: form, which editors and agents jump to.
			out = append(out, fmt.Sprintf("%s: warning: %s", w.locs[0], w.message))
			continue
		}
		head := "warning: " + w.message
		if w.count > 1 {
			head += fmt.Sprintf(" (%dx)", w.count)
		}
		out = append(out, head)
		for _, l := range w.locs {
			out = append(out, "  --> "+l)
		}
		if w.more > 0 {
			out = append(out, fmt.Sprintf("  ... %d more", w.more))
		}
	}
	return out
}

func (d *cargoDiagnostics) addWarning(msg, loc string) {
	d.warnN++
	var w *cargoWarning
	for _, x := range d.warnings {
		if x.message == msg {
			w = x
			break
		}
	}
	if w == nil {
		w = &cargoWarning{message: msg}
		d.warnings = append(d.warnings, w)
	}
	w.count++
	if loc == "" {
		return
	}
	for _, l := range w.locs {
		if l == loc {
			return
		}
	}
	if len(w.locs) < cargoMaxLocations {
		w.locs = append(w.locs, loc)
	} else {
		w.more++
	}
}

// condenseCargoDiagnostics reads lines once. dropBlank drops the blank lines
// outside an error frame (a build has no other use for them); a test run keeps
// them because its failure sections are laid out with them.
func condenseCargoDiagnostics(lines []string, dropBlank bool) *cargoDiagnostics {
	d := &cargoDiagnostics{}
	for i := 0; i < len(lines); {
		line := lines[i]
		m := reCargoDiagHeader.FindStringSubmatch(line)
		switch {
		case reCargoDiagProgress.MatchString(line), reCargoDiagRollUp.MatchString(line):
			i++
		case m != nil && m[1] == "warning":
			loc := ""
			j := i + 1
			for ; j < len(lines) && lines[j] != "" && reCargoDiagFrame.MatchString(lines[j]); j++ {
				if lm := reCargoDiagLocation.FindStringSubmatch(lines[j]); lm != nil && loc == "" {
					loc = lm[1]
				}
			}
			if j < len(lines) && lines[j] == "" {
				j++
			}
			d.addWarning(m[2], loc)
			i = j
		case m != nil && isCargoErrorFrame(line):
			d.errN++
			j := i + 1
			for ; j < len(lines) && lines[j] != "" && reCargoDiagFrame.MatchString(lines[j]); j++ {
			}
			if j < len(lines) && lines[j] == "" {
				j++
			}
			d.rest = append(d.rest, trimCargoErrorFrame(lines[i:j])...)
			i = j
		case line == "" && dropBlank:
			i++
		default:
			if line != "" && !isCargoRollUp(line) {
				d.unknown++
			}
			d.rest = append(d.rest, line)
			i++
		}
	}
	return d
}

// isCargoRollUp is true for the lines cargo and rustc print around an error.
func isCargoRollUp(line string) bool {
	for _, p := range []string{"error: aborting due to", "error: could not compile", "error: test failed", "For more information about this error", "Some errors have detailed explanations"} {
		if strings.HasPrefix(line, p) {
			return true
		}
	}
	return false
}

// isCargoErrorFrame is true for a rustc error header; the cargo roll-ups
// ("aborting due to", "could not compile", "test failed") are single lines
// kept as unknown lines.
func isCargoErrorFrame(line string) bool {
	if !strings.HasPrefix(line, "error") {
		return false
	}
	for _, p := range []string{"error: aborting due to", "error: could not compile", "error: test failed"} {
		if strings.HasPrefix(line, p) {
			return false
		}
	}
	return true
}

// cargoToolLabel names the command in the header: clippy leaves its lint URL
// in the output, check prints only "Checking".
func cargoToolLabel(input string) string {
	switch {
	case strings.Contains(input, "rust-clippy"):
		return "cargo clippy"
	case strings.Contains(input, "Checking ") && !strings.Contains(input, "Compiling "):
		return "cargo check"
	}
	return "cargo build"
}

// compressCargoDiagnostics is the body of the cargo build and clippy
// compressors. Input that is not complete plain text, or that holds no
// diagnostic, comes back unchanged.
func compressCargoDiagnostics(input []byte, reasonPrefix string) ([]byte, bool, string) {
	s := string(input)
	if len(input) == 0 || len(input) > MaxProcessableBytes || input[len(input)-1] != '\n' || !validCargoText(s) {
		return input, false, reasonPrefix + "_invalid_or_incomplete_input"
	}
	d := condenseCargoDiagnostics(strings.Split(strings.TrimSuffix(s, "\n"), "\n"), true)
	if d.warnN+d.errN == 0 {
		return input, false, reasonPrefix + "_no_diagnostics"
	}
	if d.errN > 0 && d.unknown > 0 {
		// An error next to a line this reader does not know (a panic, an
		// internal compiler error): keep the whole transcript.
		return input, false, reasonPrefix + "_unrecognized_line"
	}
	var b strings.Builder
	if d.errN != 0 || d.warnN != 1 {
		// A lone warning needs no count line: the diagnostic is the whole output.
		fmt.Fprintf(&b, "%s: %s, %s\n", cargoToolLabel(s),
			pluralCount(d.errN, "error", "errors"), pluralCount(d.warnN, "warning", "warnings"))
	}
	for _, l := range append(d.warningLines(), d.rest...) {
		b.WriteString(l + "\n")
	}
	if b.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(b.String()), true, fmt.Sprintf("compressed cargo diagnostics (%d errors, %d warnings)", d.errN, d.warnN)
}

func validCargoText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsAny(s, "\r\x00\x1b")
}
