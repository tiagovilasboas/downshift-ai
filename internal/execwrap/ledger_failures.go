// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// LedgerFailuresFileName counts the exec-ledger appends that failed. A cut
// whose row could not be written is delivered but uncounted; this file holds
// only the number and the time of the last failure, never a path or text.
const LedgerFailuresFileName = "ledger-write-failures.json"

// LedgerFailures is the content of the counter file.
type LedgerFailures struct {
	Count int64  `json:"count"`
	Last  string `json:"last,omitempty"` // RFC 3339, UTC
}

// RecordLedgerFailure adds one to the counter. It never returns an error and
// never blocks: hooks fail open, so a counter that cannot be written (the
// state directory itself is unwritable) is dropped. Concurrent hooks may lose
// an increment; the count is a floor, which is enough to raise the warning.
func RecordLedgerFailure(now time.Time) {
	p, err := paths.Join(LedgerFailuresFileName)
	if err != nil {
		return
	}
	cur, _ := ReadLedgerFailures()
	cur.Count++
	cur.Last = now.UTC().Format(time.RFC3339)
	b, err := json.Marshal(cur)
	if err != nil {
		return
	}
	_ = os.WriteFile(p, b, 0o600)
}

// ReadLedgerFailures returns the counter. A missing or unreadable file is zero.
func ReadLedgerFailures() (LedgerFailures, error) {
	var out LedgerFailures
	p, err := paths.Join(LedgerFailuresFileName)
	if err != nil {
		return out, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return LedgerFailures{}, err
	}
	return out, nil
}
