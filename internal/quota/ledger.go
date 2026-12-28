// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// The limit ledger keeps every changed limit reading next to the quota cache:
// window, used percentage, reset time, reading time and hashed session id.
const (
	ledgerName     = "quota-ledger.jsonl"
	ledgerMaxBytes = 1 << 20
	ledgerMaxAge   = 35 * 24 * time.Hour
)

// LedgerWindow is one limit window in a reading.
type LedgerWindow struct {
	ID    string    `json:"id"`
	Used  float64   `json:"used"`
	Reset time.Time `json:"reset,omitzero"`
}

// LedgerEntry is one reading. It holds no prompt and no path.
type LedgerEntry struct {
	At      time.Time      `json:"at"`
	Harness string         `json:"harness"`
	Session string         `json:"session,omitempty"`
	Windows []LedgerWindow `json:"windows"`
}

func sameReading(a, b []LedgerWindow) bool {
	return slices.EqualFunc(a, b, func(x, y LedgerWindow) bool {
		return x.ID == y.ID && x.Used == y.Used && x.Reset.Equal(y.Reset)
	})
}

// appendLedger adds s to the ledger in dir. The caller holds the quota lock.
// A reading equal to the last one of the same harness and session is skipped.
func appendLedger(dir string, s Snapshot, sessionID string) error {
	e := LedgerEntry{At: s.ObservedAt.UTC(), Harness: s.Harness, Session: telemetry.HashSessionID(sessionID)}
	for _, w := range s.Windows {
		if w.UsedPercent != nil {
			e.Windows = append(e.Windows, LedgerWindow{ID: w.ID, Used: *w.UsedPercent, Reset: w.ResetsAt.UTC()})
		}
	}
	if len(e.Windows) == 0 {
		return nil
	}
	path := filepath.Join(dir, ledgerName)
	old, err := readLedgerBytes(path)
	if err != nil {
		return err
	}
	for rest := bytes.TrimRight(old, "\n"); len(rest) > 0; {
		i := bytes.LastIndexByte(rest, '\n')
		var last LedgerEntry
		if json.Unmarshal(rest[i+1:], &last) == nil && last.Harness == e.Harness && last.Session == e.Session {
			if sameReading(last.Windows, e.Windows) {
				return nil
			}
			break
		}
		rest = rest[:max(i, 0)]
	}
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	if len(old) > 0 && old[len(old)-1] != '\n' {
		line = append([]byte{'\n'}, line...) // close a line a dead writer left open
	}
	first, _, _ := bytes.Cut(old, []byte{'\n'})
	var oldest LedgerEntry
	aged := json.Unmarshal(first, &oldest) == nil && e.At.Sub(oldest.At) > ledgerMaxAge+24*time.Hour
	if aged || len(old)+len(line) > ledgerMaxBytes {
		return rewriteLedger(path, append(old, line...), e.At.Add(-ledgerMaxAge))
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(line)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// rewriteLedger keeps the newest readable lines since cutoff, up to half the
// size cap, and replaces the file atomically.
func rewriteLedger(path string, data []byte, cutoff time.Time) error {
	lines := bytes.Split(data, []byte{'\n'})
	var keep [][]byte
	size := 0
	for i := len(lines) - 1; i >= 0; i-- {
		var e LedgerEntry
		if json.Unmarshal(lines[i], &e) != nil || e.At.Before(cutoff) {
			continue
		}
		if size += len(lines[i]) + 1; size > ledgerMaxBytes/2 {
			break
		}
		keep = append(keep, lines[i])
	}
	slices.Reverse(keep)
	tmp, err := os.CreateTemp(filepath.Dir(path), ".quota-ledger-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(bytes.Join(keep, []byte{'\n'}), '\n'))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// readLedgerBytes returns the ledger's tail within twice the size cap; a
// missing file is empty.
func readLedgerBytes(path string) ([]byte, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > 2*ledgerMaxBytes {
		if _, err := f.Seek(-2*ledgerMaxBytes, io.SeekEnd); err != nil {
			return nil, err
		}
	}
	return io.ReadAll(io.LimitReader(f, 2*ledgerMaxBytes))
}

// ReadLedger returns the retained readings, skipping lines it cannot decode.
func ReadLedger(now time.Time) ([]LedgerEntry, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := readLedgerBytes(filepath.Join(filepath.Dir(p), ledgerName))
	if err != nil {
		return nil, err
	}
	var out []LedgerEntry
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		var e LedgerEntry
		if json.Unmarshal(line, &e) == nil && e.Harness != "" && !e.At.Before(now.Add(-ledgerMaxAge)) {
			out = append(out, e)
		}
	}
	return out, nil
}
