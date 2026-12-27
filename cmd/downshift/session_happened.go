// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// sessionHappened is what one session's commands, reads and tool results did:
// counts and sizes measured in the shared exec log, whatever the harness. It
// says nothing of savings; the working-memory line does.
type sessionHappened struct {
	Runs int `json:"runs"`
	// Failed is a floor: a harness may call its post-run hook only for
	// commands that passed, so a zero is never printed as "none failed".
	Failed int `json:"failed_seen"`
	// RepeatedOutputs came back RepeatedTimes more times, unchanged: the
	// report's repeated-output rule (repeatFacts), without its display floor.
	RepeatedOutputs int            `json:"repeated_outputs"`
	RepeatedTimes   int            `json:"repeated_times"`
	RepeatedBytes   int64          `json:"repeated_bytes"`
	Largest         *largestOutput `json:"largest,omitempty"`
}

// largestOutput is the run whose output took the most room in the context. ID
// reads the original back; it is empty when nothing was stored.
type largestOutput struct {
	Family string `json:"family"`
	Bytes  int64  `json:"bytes"`
	ID     string `json:"id,omitempty"`
	Time   string `json:"time"`
}

// whatHappened reads one session's rows. Nil when the log has none: the
// session is unknown or its harness records no session with its runs.
func whatHappened(events []execwrap.Event, session string) *sessionHappened {
	if session == "" {
		return nil
	}
	h := &sessionHappened{}
	var own []execwrap.Event
	for _, e := range events {
		if e.Session != session || e.Entry == execwrap.EntryDirect || e.NotARun() {
			continue
		}
		own = append(own, e)
		h.Runs++
		if e.ExitClass != execwrap.ExitClassZero {
			h.Failed++
		}
		if n := e.SeenBytes(); n > 0 && (h.Largest == nil || n > h.Largest.Bytes) {
			h.Largest = &largestOutput{Family: string(e.Family), Bytes: n, ID: e.Kept, Time: e.TS}
		}
	}
	if h.Runs == 0 {
		return nil
	}
	for _, f := range repeatFacts(own, time.Time{}) {
		h.RepeatedOutputs += f.Outputs
		h.RepeatedTimes += f.Repeats
		h.RepeatedBytes += f.Bytes
	}
	return h
}

// line is the text under the session tree, "" when there is nothing to say.
func (h *sessionHappened) line() string {
	if h == nil {
		return ""
	}
	s := fmt.Sprintf("What happened (this session, measured): %s", countOf(h.Runs, "run"))
	if h.Failed > 0 {
		s += fmt.Sprintf(", %d seen failing", h.Failed)
	}
	if h.RepeatedOutputs > 0 {
		s += fmt.Sprintf("; %s came back unchanged %s (%s)", countOf(h.RepeatedOutputs, "output"),
			countOf(h.RepeatedTimes, "more time"), accounting.FormatBytes(h.RepeatedBytes))
	}
	if l := h.Largest; l != nil {
		s += fmt.Sprintf("; largest output in context %s (%s", accounting.FormatBytes(l.Bytes), l.Family)
		if l.ID != "" {
			s += ", `downshift retrieve " + l.ID + "`"
		}
		s += ")"
	}
	return s
}

func countOf(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
