// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// Reading a month of transcripts takes tens of seconds on a busy machine, and
// almost all of it was read by the previous report. So one full read a day is
// enough: the reports after it read only the files changed since, and take the
// cached verdict of every older row.
const (
	honorFullEvery = 24 * time.Hour
	// honorOverlap is re-read before the last full read, for rows and
	// transcript lines written while it ran.
	honorOverlap = 10 * time.Minute
)

// HonorFull records one harness's last full transcript read: when it began,
// the window it covered (days, 0 is all time) and a fingerprint of the
// transcript directories. It holds no path.
type HonorFull struct {
	At    int64  `json:"at"`
	Days  int    `json:"days"`
	Roots string `json:"roots"`
}

// covers reports whether a check of the last days, over roots, may start from
// this read instead of from nothing.
func (f HonorFull) covers(days int, roots string, now time.Time) bool {
	age := now.Sub(time.Unix(f.At, 0))
	inWindow := f.Days <= 0 || (days > 0 && days <= f.Days)
	return f.At > 0 && age >= 0 && age < honorFullEvery && inWindow && f.Roots == roots
}

// HonorReader checks one harness's rows against the transcripts changed since
// a moment; the zero time reads the whole window. Like HonorClassifier, a nil
// answer means the transcripts could not be read.
type HonorReader func(harness string, rows []execwrap.Event, since time.Time) []string

// IncrementalHonor is the classifier behind the report: read, but only over
// what the harness's last full read (full) did not see. Rows older than that
// read keep their cached verdict; a new row is looked up in the files changed
// since. It reads in full when there is no recent full read of this window and
// these directories, or when a row of the window has no cached verdict.
//
// Rows that repeat one output share a key, and the result an old row stands for
// may be in a file not read this time. The old row is still matched first, so
// the error can only be a new row called not found, which the next full read
// corrects.
func IncrementalHonor(read HonorReader, cache HonorVerdictCache, full map[string]HonorFull, roots func(harness string) string, days int, now time.Time) HonorClassifier {
	return func(harness string, rows []execwrap.Event) []string {
		last, ok := full[harness]
		if !ok || !last.covers(days, roots(harness), now) {
			return read(harness, rows, time.Time{})
		}
		since := time.Unix(last.At, 0).Add(-honorOverlap)
		old := make([]string, len(rows)) // "" marks a new row
		fresh := 0
		for i, ev := range rows {
			at, err := time.Parse(time.RFC3339, ev.TS)
			if err == nil && !at.Before(since) {
				fresh++
				continue
			}
			c, cached := cache[honorRowKey(ev)]
			switch {
			case cached:
				old[i] = verdictFromCode(c.V)
			case err != nil || (days > 0 && at.Before(now.AddDate(0, 0, -days))):
				old[i] = execwrap.HonorUnverified // outside the report window
			default:
				return read(harness, rows, time.Time{})
			}
		}
		if fresh == 0 {
			return old
		}
		got := read(harness, rows, since)
		if got == nil {
			return read(harness, rows, time.Time{})
		}
		for i, v := range old {
			if v != "" && i < len(got) && got[i] != execwrap.HonorHonored {
				got[i] = v
			}
		}
		return got
	}
}

// LoadHonorFull reads when each harness was last read in full.
func LoadHonorFull() map[string]HonorFull {
	path, err := HonorCachePath()
	if err != nil {
		return nil
	}
	return readHonorCacheFile(path).Full
}

// MarkHonorFull records full reads next to the verdicts they produced. Call it
// after the verdicts are saved: a mark without them only costs a full read.
func MarkHonorFull(reads map[string]HonorFull) error {
	if len(reads) == 0 {
		return nil
	}
	path, err := HonorCachePath()
	if err != nil {
		return err
	}
	f := readHonorCacheFile(path)
	if f.Full == nil {
		f.Full = map[string]HonorFull{}
	}
	for h, r := range reads {
		f.Full[h] = r
	}
	return writeHonorCacheFile(path, f)
}
