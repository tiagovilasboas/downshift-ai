// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
)

// The warning digest of a cargo build, check or clippy run (cargo_diagnostics.go).

const cargoMaxLocations = 3

// cargoWarning is one digest entry: the frames whose messages match once their
// `quoted` names are blanked.
type cargoWarning struct {
	key     string // the message with its `quoted` names blanked
	message string // the first message seen
	varied  bool   // a later message named something else
	count   int
	sites   []cargoWarningSite
	more    int
}

// cargoWarningSite is one place a warning was printed and the names it quoted.
type cargoWarningSite struct{ loc, names string }

// warningLines renders the grouped warnings. An entry whose frames all printed
// the same message shows it; one whose names varied shows the blanked message
// and the names next to each location.
func (d *cargoDiagnostics) warningLines() []string {
	var out []string
	for _, w := range d.warnings {
		if w.count == 1 && len(w.sites) == 1 {
			// One warning at one place: one line in the compiler's own
			// file:line:col: warning: form, which editors and agents jump to.
			out = append(out, fmt.Sprintf("%s: warning: %s", w.sites[0].loc, w.message))
			continue
		}
		head := "warning: " + w.message
		if w.varied {
			head = "warning: " + w.key
		}
		if w.count > 1 {
			head += fmt.Sprintf(" (%dx)", w.count)
		}
		out = append(out, head)
		for _, s := range w.sites {
			l := "  --> " + s.loc
			if w.varied {
				l += " " + s.names
			}
			out = append(out, l)
		}
		if w.more > 0 {
			out = append(out, fmt.Sprintf("  ... %d more", w.more))
		}
	}
	return out
}

// addWarning counts one warning frame. A frame with a location joins the entry
// whose message matches once the `quoted` names are blanked, so "unused
// variable: `a`" and "unused variable: `b`" are one entry; a frame without one
// (a cargo-level warning) joins only an identical message.
func (d *cargoDiagnostics) addWarning(msg, loc string) {
	d.warnN++
	key, names := msg, ""
	if loc != "" {
		key = reCargoQuoted.ReplaceAllString(msg, "`…`")
		names = strings.Join(reCargoQuoted.FindAllString(msg, -1), " ")
	}
	var w *cargoWarning
	for _, x := range d.warnings {
		if x.key == key {
			w = x
			break
		}
	}
	if w == nil {
		w = &cargoWarning{key: key, message: msg}
		d.warnings = append(d.warnings, w)
	}
	w.varied = w.varied || msg != w.message
	w.count++
	if loc == "" {
		return
	}
	site := cargoWarningSite{loc: loc, names: names}
	for _, s := range w.sites {
		if s == site {
			return
		}
	}
	if len(w.sites) < cargoMaxLocations {
		w.sites = append(w.sites, site)
	} else {
		w.more++
	}
}
