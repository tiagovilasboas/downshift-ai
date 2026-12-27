// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// nearRepeatMinRun is the shortest run of near-identical lines that folds.
const nearRepeatMinRun = 3

// reLogClock splits a log line into the time that opens it, with its date if it
// has one, and the rest.
var reLogClock = lazyre.New(`^[^0-9A-Za-z]{0,2}((?:[0-9]{4}[-/][0-9]{2}[-/][0-9]{2}[T ])?[0-9]{2}:[0-9]{2}:[0-9]{2})([^0-9:].*)?$`)

// nearRepeatKey is a line with every digit run replaced by "#", so lines that
// differ only by a timestamp, id or counter share a key. The class of an HTTP
// status stays in it (withStatusClass).
func nearRepeatKey(l string) string {
	var b strings.Builder
	inDigits := false
	for i := 0; i < len(l); i++ {
		if c := l[i]; c >= '0' && c <= '9' {
			if !inDigits {
				b.WriteByte('#')
			}
			inDigits = true
			continue
		}
		inDigits = false
		b.WriteByte(l[i])
	}
	return withStatusClass(b.String(), []byte(l))
}

// FoldNearRepeats folds a run of 3 or more consecutive lines that are equal
// once digit runs are masked (timestamps, ids, counters) into the first line,
// a "(N similar lines)" marker and the last line. The run must read as a log
// (logRun), whose hidden lines come back only with the stored original, or
// advance by constant steps, so that the hidden lines can be worked out from
// the ones shown. In any other run the numbers are the data (a table, dated file
// names, line positions) and it stays whole. Blank lines and lines with a
// danger word are never folded; exact repeats are LosslessText's job. It is
// lossy: the caller runs it only once the original is stored. It returns false
// when nothing folds or the gain is under 10%.
func FoldNearRepeats(data []byte) ([]byte, bool) {
	if len(data) < rtkMinBytes || len(data) > MaxProcessableBytes {
		return data, false
	}
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	folded := false
	for i := 0; i < len(lines); {
		j := i + 1
		if foldable(lines[i]) {
			key := nearRepeatKey(lines[i])
			for j < len(lines) && foldable(lines[j]) && nearRepeatKey(lines[j]) == key {
				j++
			}
		}
		if j-i >= nearRepeatMinRun && (logRun(lines[i:j]) || evenSteps(lines[i:j])) {
			out = append(out, lines[i], fmt.Sprintf("(%d similar lines)", j-i-2), lines[j-1])
			folded = true
		} else {
			out = append(out, lines[i:j]...)
		}
		i = j
	}
	if !folded {
		return data, false
	}
	res := strings.Join(out, "\n")
	if float64(len(data)-len(res)) < rtkMinGain*float64(len(data)) {
		return data, false
	}
	return []byte(res), true
}

func foldable(l string) bool {
	return strings.TrimSpace(l) != "" && !genericHasDanger(l)
}

// logRun reports whether the lines read as a log: each opens with a time that
// never goes backwards and names no path. A table that opens with its time, in
// time order and with no path, still reads as one.
func logRun(run []string) bool {
	last := ""
	for _, l := range run {
		m := reLogClock.FindStringSubmatch(l)
		if m == nil || m[1] < last || strings.ContainsAny(m[2], `/\`) {
			return false
		}
		last = m[1]
	}
	return true
}

// evenSteps reports whether every number of the lines, which share one
// nearRepeatKey, moves by the same step from each line to the next (a step of
// zero included). A number past 64 bits counts as uneven.
func evenSteps(run []string) bool {
	first, ok := lineNumbers(run[0])
	if !ok {
		return false
	}
	var step []int64
	for prev, rest := first, run[1:]; len(rest) > 0; rest = rest[1:] {
		cur, ok := lineNumbers(rest[0])
		if !ok || len(cur) != len(prev) {
			return false
		}
		for i := range cur {
			switch d := cur[i] - prev[i]; {
			case len(step) < len(cur):
				step = append(step, d)
			case step[i] != d:
				return false
			}
		}
		prev = cur
	}
	return true
}

// lineNumbers returns the digit runs of l as numbers; ok is false when one
// does not fit in 64 bits.
func lineNumbers(l string) (nums []int64, ok bool) {
	for i := 0; i < len(l); i++ {
		j := digitsEnd(l, i)
		if j == i {
			continue
		}
		n, err := strconv.ParseInt(l[i:j], 10, 64)
		if err != nil {
			return nil, false
		}
		nums = append(nums, n)
		i = j
	}
	return nums, true
}
