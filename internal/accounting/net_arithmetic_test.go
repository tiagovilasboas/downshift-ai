// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// termRe reads " − label N B" and "= net N B" terms, skipping the
// parenthesised detail of the read-back.
var termRe = regexp.MustCompile(`(gross cut|− [a-z ]+|= net) (-?[0-9,]+) B`)

func parseGrouped(t *testing.T, s string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(strings.ReplaceAll(s, ",", ""), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// The printed terms of the arithmetic line add up to the printed net, which
// is the Compactor's SavedBytes, on a log with every kind of subtraction.
func TestNetArithmeticAddsUp(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	ts := now.Add(-time.Hour).Format(time.RFC3339)
	ok := execwrap.ExitClassZero
	caps := execwrap.OutputCaps{"h": {execwrap.DeliveryShell: {Success: execwrap.OutputLimit{InlineBytes: 30000, OverflowBytes: 2000}}}}
	evs := execwrap.ApplyOutputCaps([]execwrap.Event{
		{TS: ts, Entry: execwrap.EntryHook, Session: "s", Harness: "h", ExitClass: ok, RawBytes: 100000, EmittedBytes: 500, Compacted: true, RetrievedBytes: 100000},
		{TS: ts, Entry: execwrap.EntryHook, Session: "s", Harness: "h", ExitClass: ok, RawBytes: 20000, EmittedBytes: 500, Compacted: true, RetrievedBytes: 300},
		{TS: ts, Entry: execwrap.EntryPostToolUse, Session: "s", Harness: "h", Family: execwrap.FamilyGoTest, ExitClass: ok, RawBytes: 9000, EmittedBytes: 1000, Compacted: true, Honor: execwrap.HonorNotFound},
		{TS: ts, Entry: execwrap.EntryPostToolUse, Session: "s", Harness: "h", Family: execwrap.FamilyGoTest, ExitClass: ok, RawBytes: 7000, EmittedBytes: 1000, Compacted: true, Honor: execwrap.HonorNoTranscript},
		{TS: ts, Entry: execwrap.EntryAddedNudge, Session: "s", Harness: "h", Family: "other", Passthrough: execwrap.PassthroughAdded, AddedBytes: 250},
	}, caps)
	c := Compute(nil, evs, Scope{Kind: ScopeAll}).Compactor
	line := NetArithmeticText(c)
	terms := termRe.FindAllStringSubmatch(line, -1)
	if len(terms) != 6 {
		t.Fatalf("want gross, 4 subtractions and net in %q, got %v", line, terms)
	}
	var sum, net int64
	for _, m := range terms {
		n := parseGrouped(t, m[2])
		switch {
		case m[1] == "gross cut":
			sum += n
		case m[1] == "= net":
			net = n
		default:
			sum -= n
		}
	}
	if sum != net || net != c.SavedBytes {
		t.Fatalf("terms sum to %d, printed net %d, SavedBytes %d: %q", sum, net, c.SavedBytes, line)
	}
	if NetArithmeticText(Compactor{}) != "" {
		t.Error("an empty Compactor prints a line")
	}
}
