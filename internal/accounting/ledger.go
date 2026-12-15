// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// Ledger is the token ledger every surface shows over one Scope, tokens only,
// never money. Routing tokens are per harness (Numbers.Routing) and never
// summed across harnesses, so the ledger holds only what is not per harness
// routing: the Compactor estimate and the delegate workers.
type Ledger struct {
	// CompactorSaved is the output `downshift compactor` kept out of the
	// context: saved bytes / Scope.Calibration's ratio. An estimate.
	CompactorSaved int64 `json:"compactor_saved"`
	// DirectSaved is the part of CompactorSaved from direct runs
	// (Numbers.Direct): an "of which", already inside it.
	DirectSaved int64 `json:"direct_saved,omitempty"`
	// CompactorEstimate names how CompactorSaved was derived: the ratio and
	// whether it is calibrated (tokencalib.Calibration.Label).
	CompactorEstimate string `json:"compactor_estimate"`
	// TokenRatio is the bytes per token used, whether it is calibrated, on how
	// many steps and from which log format.
	TokenRatio tokencalib.View `json:"token_ratio"`
	// Workers is the tokens the MCP delegate workers spent, per CLI. They are
	// additional to the routed spawns, never part of them (see WorkerTokens). Absent when no
	// worker ended in the scope; worker events carry no session, so a session
	// scope has none.
	Workers []WorkerTokens `json:"workers,omitempty"`
}

// ledgerOf builds the Ledger from the Numbers Compute already holds, so the
// ledger and every other figure share one window.
func ledgerOf(n Numbers) Ledger {
	label, view := ratioForRows(n.Compactor.ByModel, n.Scope.Calibration)
	return Ledger{
		CompactorSaved:    n.Compactor.Tokens,
		DirectSaved:       n.Direct.Tokens,
		CompactorEstimate: label,
		TokenRatio:        view,
		Workers:           n.workers,
	}
}

// LedgerLine is the printed ledger for scope, e.g.
// "Token ledger (last 7 days): 45k cut by the compactor, all harnesses and direct runs (estimate: saved bytes / 4)".
// Routing tokens are per harness and printed apart (readout.PrintRouting).
func LedgerLine(l Ledger, scope Scope) string {
	return fmt.Sprintf("Token ledger (%s): %s cut by the compactor, all harnesses and direct runs (%s)",
		scope.Label(),
		readout.ShortTokens(l.CompactorSaved),
		l.CompactorEstimate)
}

// CompactorScopeLine formats the Compactor's net cut percentage, byte totals,
// run counts, and window/harness scope for `downshift stats`, matching the
// byte-basis net cut shown in `downshift report`. Returns "" when no commands
// ran in scope. Direct runs are in c; DirectScopeLine prints them as an "of which".
func CompactorScopeLine(c Compactor, scope Scope) string {
	if c.Commands == 0 {
		return ""
	}
	line := fmt.Sprintf("Compactor (%s, all harnesses, direct runs included): %s", scope.Label(), cutFigures(c))
	if c.RetrievedBytes > 0 {
		line += fmt.Sprintf(" · %s read back%s", FormatBytes(c.RetrievedBytes), ReadBackApartText(c))
	}
	if c.AddedBytes > 0 {
		line += fmt.Sprintf(" · %s added context%s", FormatBytes(c.AddedBytes), addedKindsText(c.AddedByKind))
	}
	return line + notRunsText(c) + " (use `downshift report` for per-harness)"
}

// DirectScopeLine is the direct runs of the window on their own line, e.g.
// "Direct runs (last 30 days, no session, not in the figures above): 40%
// (1.0 MiB of 2.5 MiB) net cut, 12 runs, 9 compacted, ~262k tokens".
// Returns "" when there was none.
func DirectScopeLine(c Compactor, scope Scope) string {
	if c.Commands == 0 && c.Refused == 0 && c.Retrieves == 0 {
		return ""
	}
	line := fmt.Sprintf("Of which direct runs (%s, no session, already in the figures above): %s, ~%s tokens",
		scope.Label(), cutFigures(c), readout.ShortTokens(c.Tokens))
	if c.RetrievedBytes > 0 {
		line += fmt.Sprintf(" · %s read back%s", FormatBytes(c.RetrievedBytes), ReadBackApartText(c))
	}
	return line + notRunsText(c)
}

// cutFigures is "37% (88.0 MiB of 236.2 MiB) net cut, 35606 runs, 5092 compacted".
func cutFigures(c Compactor) string {
	cut := "-"
	if shown := c.ShownBytes(); shown > 0 {
		pct := 100 * float64(c.SavedBytes) / float64(shown)
		cut = fmt.Sprintf("%.0f%% (%s of %s)", pct, FormatBytes(c.SavedBytes), FormatBytes(shown))
	}
	return fmt.Sprintf("%s net cut, %d runs, %d compacted%s", cut, c.Commands, c.Compacted, prefixed(BaselineText(c)))
}

// notRunsText names the rows that ran no program, counted apart.
func notRunsText(c Compactor) string {
	if c.Refused == 0 && c.Retrieves == 0 {
		return ""
	}
	return fmt.Sprintf(" · not runs: %d refused, %d retrieve", c.Refused, c.Retrieves)
}

// FormatBytes divides by 1024 and labels the unit KiB or MiB.
func FormatBytes(n int64) string {
	switch {
	case n >= 1<<20 || n <= -(1<<20):
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10 || n <= -(1<<10):
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
