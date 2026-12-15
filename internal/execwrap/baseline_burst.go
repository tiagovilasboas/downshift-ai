// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// BurstShare is one row's part of a burst: direct runs of the same harness and session
// in one tool call (same second without an id). A loop, a script or a
// chain can produce several rows. The harness applies its limit once to
// the call's whole output, so the burst is measured as one output and each
// row gets the part of its baseline and seen bytes in proportion to its own
// raw and emitted bytes.
type BurstShare struct {
	Baseline, Seen int64
	Runs           int // rows in the burst
}

// burstKey groups direct shell runs by harness, session and tool call.
type burstKey struct{ harness, session, call, ts string }

// applyBurstShares sets Burst on every direct shell run that shares its
// burst key with another one. A run alone keeps its own limit.
// evs is modified in place and returned.
func applyBurstShares(evs []Event) []Event {
	groups := map[burstKey][]int{}
	for i, ev := range evs {
		evs[i].Burst = nil
		if ev.DeliveredBy() != DeliveryShell || !ev.directShellRun() || ev.Limit.InlineBytes <= 0 {
			continue
		}
		k := burstKey{harness: ev.Harness, session: ev.Session, call: ev.ToolUse}
		if k.call == "" {
			k.ts = ev.TS
		}
		groups[k] = append(groups[k], i)
	}
	for _, idx := range groups {
		if len(idx) < 2 {
			continue
		}
		shareBurst(evs, idx)
	}
	return evs
}

// shareBurst measures the rows at idx as one output under the strictest
// limit among them and splits the result by each row's bytes.
func shareBurst(evs []Event, idx []int) {
	var raw, emitted int64
	limit := evs[idx[0]].Limit
	for _, i := range idx {
		raw += evs[i].RawBytes
		emitted += evs[i].EmittedBytes
		if l := evs[i].Limit; l.InlineBytes < limit.InlineBytes {
			limit = l
		}
	}
	baseline, seen := shownOf(raw, limit), shownOf(emitted, limit)
	// Split cumulative totals so integer division never drops a byte.
	var rawSoFar, emittedSoFar, assignedBaseline, assignedSeen int64
	for _, i := range idx {
		rawSoFar += evs[i].RawBytes
		emittedSoFar += evs[i].EmittedBytes
		b, s := part(baseline, rawSoFar, raw), part(seen, emittedSoFar, emitted)
		evs[i].Burst = &BurstShare{
			Baseline: b - assignedBaseline,
			Seen:     s - assignedSeen,
			Runs:     len(idx),
		}
		assignedBaseline, assignedSeen = b, s
	}
}

// shownOf is what a harness with limit l shows of an output of n bytes.
func shownOf(n int64, l OutputLimit) int64 {
	if n <= l.InlineBytes {
		return n
	}
	if l.OverflowBytes <= 0 {
		return l.InlineBytes
	}
	return min(n, l.OverflowBytes)
}

// part is total split in proportion n/of; zero when of is.
func part(total, n, of int64) int64 {
	if of <= 0 {
		return 0
	}
	return total * n / of
}

// directShellRun is a run typed into a harness's shell tool outside any hook:
// entry direct, or a legacy row with no entry (or entry "unknown") and no
// session.
func (e Event) directShellRun() bool {
	return e.Entry == EntryDirect || ((e.Entry == "" || e.Entry == "unknown") && e.Session == "")
}
