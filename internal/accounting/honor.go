// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// HonorClassifier is the port the honor check reads transcripts through. Given
// one harness and its compacted post-run rows, it returns one verdict per row,
// in order: execwrap.HonorHonored, HonorNotFound or HonorUnverified (a
// "mismatch" verdict counts as not found). It makes at most one transcript
// read per call. The caller injects it, so accounting reads no adapter.
type HonorClassifier func(harness string, rows []execwrap.Event) []string

// ApplyHonor returns evs with Honor set on every compacted post-run row, one
// classifier call per harness whatever the number of rows, so a 30-day report
// reads each harness's transcripts once. A harness with no transcript reader
// answers unverified for its rows. evs is not changed; a nil classifier
// returns it as is.
func ApplyHonor(evs []execwrap.Event, classify HonorClassifier) []execwrap.Event {
	if classify == nil {
		return evs
	}
	byHarness := map[string][]int{}
	for i, ev := range evs {
		if ev.Entry == entryPostToolUse && ev.Compacted {
			byHarness[ev.Harness] = append(byHarness[ev.Harness], i)
		}
	}
	if len(byHarness) == 0 {
		return evs
	}
	out := make([]execwrap.Event, len(evs))
	copy(out, evs)
	for h, idx := range byHarness {
		rows := make([]execwrap.Event, len(idx))
		for k, i := range idx {
			rows[k] = evs[i]
		}
		verdicts := classify(h, rows)
		for k, i := range idx {
			out[i].Honor = execwrap.HonorUnverified
			if k < len(verdicts) && verdicts[k] == execwrap.HonorHonored {
				out[i].Honor = execwrap.HonorHonored
			} else if k < len(verdicts) && (verdicts[k] == execwrap.HonorNotFound || verdicts[k] == "mismatch") {
				out[i].Honor = execwrap.HonorNotFound
			}
		}
	}
	return out
}

// HonorUncheckedNote is what the surfaces that skip the post-run honor check
// (stats and the session panel: the transcript read is too heavy for a
// refreshed view) say, so their figure is not read as the verified net.
const HonorUncheckedNote = "Post-run cuts are not checked against the transcripts here, so they count as saved; run `downshift report` for the verified net."

// HasPostRunCuts reports whether evs holds a compacted post-run row, the only
// rows the honor check applies to.
func HasPostRunCuts(evs []execwrap.Event) bool {
	for _, ev := range evs {
		if ev.Entry == entryPostToolUse && ev.Compacted {
			return true
		}
	}
	return false
}

// HonorText is the honor counts next to the compactor line, for example
// "Post-run honor: 5 honored, 2 not found, 3 unverified (1200 bytes of
// not-found cuts not counted as saved)". Empty when the check did not run.
func HonorText(c Compactor) string {
	if c.Honor == nil {
		return ""
	}
	text := fmt.Sprintf("Post-run honor: %d honored · %d not found · %d unverified", c.Honor.Honored, c.Honor.NotFound, c.Honor.Unverified)
	if c.NotHonoredBytes > 0 {
		text += fmt.Sprintf(" (%d bytes of not-found cuts not counted as saved)", c.NotHonoredBytes)
	}
	return text
}
