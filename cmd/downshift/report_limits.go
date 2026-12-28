// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/quota"
)

// limitDrawDays is the weekly limit's span; it does not follow --days.
const limitDrawDays = 7

// limitDrawSessions is how many sessions each window lists.
const limitDrawSessions = 3

const limitDrawNote = "Points of the limit, from measured readings; a lower bound (resets count nothing). Session split is approximate: sessions can draw at once."

type limitDraw struct {
	Harness string             `json:"harness"`
	Windows []quota.WindowDraw `json:"windows"`
}

// limitDrawReport is the ledger read-out: harnesses with readings and the ones
// without.
type limitDrawReport struct {
	Days      int         `json:"days"`
	Harnesses []limitDraw `json:"harnesses"`
	NoReading []string    `json:"no_reading"`
}

func buildLimitDraw(now time.Time) limitDrawReport {
	out := limitDrawReport{Days: limitDrawDays, Harnesses: []limitDraw{}, NoReading: []string{}}
	entries, _ := quota.ReadLedger(now) // an unreadable ledger reads as no reading
	for _, name := range knownHarnessNames() {
		if w := quota.Draws(entries, name, now.AddDate(0, 0, -limitDrawDays)); len(w) > 0 {
			out.Harnesses = append(out.Harnesses, limitDraw{Harness: name, Windows: w})
		} else {
			out.NoReading = append(out.NoReading, name)
		}
	}
	return out
}

func limitWindowName(id string) string {
	switch id {
	case "seven_day":
		return "weekly"
	case "five_hour":
		return "5h"
	}
	return id
}

func limitPoints(v float64) string {
	return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64)
}

func limitDrawLines(r limitDrawReport) []string {
	var lines []string
	for _, h := range r.Harnesses {
		for _, w := range h.Windows {
			var parts []string
			for i, s := range w.Sessions {
				if i == limitDrawSessions {
					parts = append(parts, fmt.Sprintf("%d more", len(w.Sessions)-i))
					break
				}
				id := "unknown session"
				if s.Session != "" {
					id = s.Session[:min(8, len(s.Session))]
				}
				const at = "01-02 15:04"
				parts = append(parts, fmt.Sprintf("%s ~%s (%s to %s)", id, limitPoints(s.Points), s.First.Local().Format(at), s.Last.Local().Format(at)))
			}
			lines = append(lines, fmt.Sprintf("%s %s: %s points drawn, now %s%% used. Sessions: %s",
				h.Harness, limitWindowName(w.Window), limitPoints(w.Points), limitPoints(w.Latest), strings.Join(parts, "; ")))
		}
	}
	if len(r.NoReading) > 0 {
		lines = append(lines, "No limit reading: "+strings.Join(r.NoReading, ", ")+".")
	}
	return lines
}

// printShortLimitDraw keeps the short report quiet until a reading exists; the
// full and JSON reports always say which harnesses have none.
func printShortLimitDraw(w io.Writer, r limitDrawReport, markdown bool) {
	if len(r.Harnesses) > 0 {
		printLimitDraw(w, r, markdown)
	}
}

// printLimitDraw writes the section; markdown selects a heading and list.
func printLimitDraw(w io.Writer, r limitDrawReport, markdown bool) {
	title, bullet := "LIMIT DRAWN, LAST %d DAYS\n", "   "
	if markdown {
		title = "## Limit drawn, last %d days\n\n"
	}
	fmt.Fprintf(w, "\n"+title, r.Days)
	for _, l := range limitDrawLines(r) {
		fmt.Fprintf(w, "%s%s\n", bullet, l)
	}
	if len(r.Harnesses) > 0 {
		fmt.Fprintln(w, limitDrawNote)
	}
}
