// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// BalanceThreshold is the default size above which balanced compaction cuts
// what the agent would read (Options.BalanceThreshold overrides it). Smaller
// outputs keep the lossless result.
const BalanceThreshold = 16 << 10

// balanceConfig is the balanced cut a run applies: Options.BalanceThreshold
// and Options.BalanceLimits, read from the config file by the caller.
type balanceConfig struct {
	threshold int // bytes; 0 means BalanceThreshold
	limits    compressor.BalanceLimits
	// fallbackOnly limits a run to the fallback cut of balance_fallback.go
	// (a captured failed run: the family's own result is never cut).
	fallbackOnly bool
	// bypassFail disables lossy cuts on failing runs when the session is in an
	// active anti-loop failure streak, delivering full raw output instead.
	bypassFail bool
	// objectSlice is Shapes.ObjectSlice for this run.
	objectSlice bool
}

// limit is the size above which the balanced cut applies.
func (c balanceConfig) limit() int {
	if c.threshold <= 0 {
		return BalanceThreshold
	}
	return c.threshold
}

// BalancedEnv turns balanced compaction off when "0" and on when "1",
// over the "balanced" key of the config file.
const BalancedEnv = "DOWNSHIFT_BALANCED"

// balanceRefused families are never cut with loss: agent-desktop reads have
// their own delta. A file read is cut like any other output once CCR stored
// the raw text (decision 2026-12-09: the agent's Edit tool needs a prior Read
// tool call, and a cut cat or sed output is retrievable by id; see
// docs/internal/gap-tasks.md CMP-FILE-TEXT). The captured path
// (CompactCaptured) still returns a file read untouched.
var balanceRefused = map[Family]bool{
	FamilyAgentDesktop: true,
}

// balanceKindOf is the shape a family's output is cut as.
func balanceKindOf(family Family, argv []string) compressor.BalanceKind {
	if isNameListDiff(family, argv) {
		return compressor.BalanceLog
	}
	switch family {
	case FamilyGitDiff, FamilyGitShow:
		return compressor.BalanceDiff
	case FamilyGrep, FamilyGitGrep, FamilyRg:
		return compressor.BalanceMatches
	}
	return compressor.BalanceLog
}

// balance cuts shown, what the run would print, when it is larger than the
// threshold of cfg (BalanceThreshold by default) and keep stores the raw output, so every cut line can be
// retrieved. shown may end in a marker line, which is replaced. It reports
// false, and the caller prints shown, when balancing is off for the family,
// the output is small, the cut saves too little or the raw output could not
// be stored. A panic counts as false.
func balance(keep func(raw []byte) (string, bool), family Family, argv []string, exitCode int, raw, shown []byte, cfg balanceConfig) (res []byte, ok bool) {
	defer func() {
		if recover() != nil {
			res, ok = nil, false
		}
	}()
	threshold := cfg.threshold
	if threshold <= 0 {
		threshold = BalanceThreshold
	}
	if keep == nil || (exitCode != 0 && cfg.bypassFail) || balanceRefused[family] || len(shown) <= threshold {
		return nil, false
	}
	body := shown
	if i := markerIndex(body); i >= 0 && bytes.IndexByte(body[i:], '\n') == len(body)-i-1 {
		body = body[:i]
	}
	cut, applied := cutBody(family, argv, exitCode, raw, body, cfg.limits)
	if !applied {
		return nil, false
	}
	id, stored := keep(append([]byte(nil), raw...))
	if !stored {
		return nil, false
	}
	return append(append([]byte{}, cut...), MarkerWithID(len(raw), len(cut), id)...), true
}
