// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func TestWhatHappenedIsTheSameForEveryHarness(t *testing.T) {
	for _, caps := range core.AllHarnessCaps() {
		rows := repeatRuns(3, repeatRow(caps.Harness, "s1", "aa", execwrap.ExitClassZero))
		big := repeatRow(caps.Harness, "s1", "bb", execwrap.ExitClassNonZero)
		big.RawBytes, big.EmittedBytes = 90<<10, 50<<10
		other := repeatRow(caps.Harness, "s2", "cc", execwrap.ExitClassZero)
		other.RawBytes, other.EmittedBytes = 900<<10, 900<<10
		direct, added := big, execwrap.AddedEvent(execwrap.EntryAddedAdvice, caps.Harness, "s1", 200, time.Now())
		direct.Entry = execwrap.EntryDirect
		h := whatHappened(append(rows, big, other, direct, added), "s1")
		if h == nil || h.Runs != 4 || h.Failed != 1 || h.RepeatedOutputs != 1 || h.RepeatedTimes != 2 {
			t.Fatalf("%s: %+v", caps.Harness, h)
		}
		if h.Largest == nil || h.Largest.ID != "bb" || h.Largest.Bytes != 50<<10 {
			t.Errorf("%s: largest %+v", caps.Harness, h.Largest)
		}
	}
}

func TestWhatHappenedLine(t *testing.T) {
	row := repeatRow("codex", "s1", "", execwrap.ExitClassZero)
	one := whatHappened([]execwrap.Event{row}, "s1").line()
	if !strings.Contains(one, "1 run;") || strings.Contains(one, "failed") || strings.Contains(one, "unchanged") || strings.Contains(one, "retrieve") {
		t.Errorf("single unstored run: %q", one)
	}
	failed := row
	failed.ExitClass = execwrap.ExitClassNonZero
	if got := whatHappened([]execwrap.Event{row, failed}, "s1").line(); !strings.Contains(got, "2 runs, 1 seen failing") {
		t.Errorf("failure not named: %q", got)
	}
	row.Kept = "aa"
	many := whatHappened(repeatRuns(3, row), "s1").line()
	for _, want := range []string{"measured", "3 runs", "1 output came back unchanged 2 more times", "`downshift retrieve aa`"} {
		if !strings.Contains(many, want) {
			t.Errorf("missing %q in %q", want, many)
		}
	}
	if strings.Contains(many, "sav") {
		t.Errorf("must not speak of savings: %q", many)
	}
	for _, session := range []string{"", "unknown"} {
		if got := whatHappened([]execwrap.Event{row}, session).line(); got != "" {
			t.Errorf("session %q: %q", session, got)
		}
	}
}
