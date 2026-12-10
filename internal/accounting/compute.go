// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// Scope kinds. Every surface (report, Agents panel, progress bar) asks Compute
// with one Scope, so the routing and the Compactor share one window.
const (
	ScopeDays    = "days"
	ScopeSession = "session"
	ScopeAll     = "all"
)

// Scope is the window of one set of Numbers. Days applies to ScopeDays (<= 0
// means all time, as telemetry.FilterByDays does). SessionHash applies to
// ScopeSession and is the hashed id (telemetry.HashSessionID), never the raw one.
type Scope struct {
	Kind        string `json:"kind"`
	Days        int    `json:"days,omitempty"`
	SessionHash string `json:"session_hash,omitempty"`
	// Calibration is the bytes per token behind every token estimate of the
	// scope; the zero value is not calibrated and divides by 4.
	Calibration tokencalib.Calibration `json:"-"`
	// Since is the date (YYYY-MM-DD) of the oldest row a whole-log scope
	// covers, set by Compute; it makes the label say how far back the retained
	// log goes.
	Since string `json:"since,omitempty"`
}

// Label names the window for people: "last 30 days", "this session", "retained log, since 2026-08-01".
func (s Scope) Label() string {
	switch {
	case s.Kind == ScopeSession:
		return "this session"
	case s.Kind == ScopeDays && s.Days > 0:
		return fmt.Sprintf("last %d days", s.Days)
	}
	if s.Since != "" {
		return "retained log, since " + s.Since
	}
	return "retained log"
}

// Numbers is what every surface shows for one Scope. Counts and tokens only:
// no prompt, path, command text or raw session id.
type Numbers struct {
	Scope Scope `json:"scope"`
	// Routing is, per harness, the billable tokens that ran below the session
	// model, from readout.RoutingTokens over the scoped events. No total.
	Routing readout.RoutingView `json:"routing"`
	// Compactor is the shell-output compression over the same scope: the runs
	// a harness hook routed or a session owns. Direct runs are never in it.
	Compactor Compactor `json:"compactor"`
	// Direct is the direct runs of the scope (isDirectExec: a typed or scripted
	// `downshift compact` with no hook), totalled apart and never added to
	// Compactor, the ledger or TokensSavedEstimate. A session scope has none.
	Direct Compactor `json:"direct"`
	// ModelSwitched and EffortChanged split the spawns Downshift changed.
	ModelSwitched int `json:"model_switched"`
	EffortChanged int `json:"effort_changed"`
	// Held is every spawn left unchanged; HeldGuardrail is those kept by a
	// guardrail, and UpshiftNotApplied the upshift verdicts that did not apply.
	Held              int `json:"held"`
	HeldGuardrail     int `json:"held_guardrail"`
	UpshiftNotApplied int `json:"upshift_not_applied"`
	// TokensSavedEstimate is the Compactor's estimated tokens
	// (readout.TokensSavedEstimate), the only tokens that were not spent.
	// An estimate.
	TokensSavedEstimate int64 `json:"tokens_saved_estimate"`
	// Ledger is the Compactor estimate and the delegate workers.
	Ledger Ledger `json:"ledger"`
	// workers feeds Ledger.Workers; it is not part of the JSON itself.
	workers []WorkerTokens
	// Display holds the ready-to-print text of the figures above.
	Display Display `json:"display"`
}

// Compactor totals the exec log over one scope. Bytes are measured; Tokens is
// SavedBytes / Scope.Calibration's bytes per token and is an estimate.
type Compactor struct {
	Commands   int64 `json:"commands"`
	Compacted  int64 `json:"compacted"`
	RawBytes   int64 `json:"raw_bytes"`
	SavedBytes int64 `json:"saved_bytes"`
	Tokens     int64 `json:"tokens"`
	// RetrievedBytes is what `downshift retrieve` pulled back into context from
	// the runs counted here. SavedBytes and Tokens are net of the part netted
	// against each run's counted cut; the rest is RetrievedPastCapBytes and
	// RetrievedPastCutBytes, shown apart.
	RetrievedBytes int64 `json:"retrieved_bytes,omitempty"`
	// AddedBytes is the text Downshift put into the model's context (advice
	// notes, the nudge, the session-start line, the shell advise block), and
	// AddedTokens the same at the scope's ratio. SavedBytes and Tokens are
	// already net of it and may be negative.
	AddedBytes int64 `json:"added_bytes,omitempty"`
	// AddedByKind is AddedBytes by the entry that wrote it (added_mcp, ...).
	AddedByKind map[string]int64 `json:"added_by_kind,omitempty"`
	AddedTokens int64            `json:"added_tokens,omitempty"`
	// GrossCutBytes is the cut against what the harness would have shown, before
	// read-back, added context, cuts the harness did not honor and cuts the
	// check could not confirm: SavedBytes + RetrievedBytes - RetrievedPastCapBytes
	// - RetrievedPastCutBytes + AddedBytes + NotHonoredBytes + UnverifiedBytes.
	GrossCutBytes int64 `json:"gross_cut_bytes,omitempty"`
	// Honor is how many post-run rows the harness's transcript shows the model
	// received (honored), did not receive (not_found) or could not be checked
	// (unverified: no transcript for the harness, or outside its coverage); nil
	// when the report did not run the check. NotHonoredBytes is the cut of the
	// not-found rows: it reached the model uncut, so SavedBytes leaves it out.
	Honor           *execwrap.HonorCounts `json:"honor,omitempty"`
	NotHonoredBytes int64                 `json:"not_honored_bytes,omitempty"`
	// UnverifiedBytes is the cut of the unverified post-run rows: no proof the
	// model got it, so SavedBytes leaves it out and it is shown apart.
	UnverifiedBytes int64 `json:"unverified_bytes,omitempty"`
	// RetrievedPct is the share of gross compacted bytes pulled back via retrieve.
	RetrievedPct float64 `json:"retrieved_pct,omitempty"`
	// Refused and Retrieves are the rows that ran no program, apart from
	// Commands and RawBytes (execwrap.Summary).
	Refused   int64 `json:"refused,omitempty"`
	Retrieves int64 `json:"retrieves,omitempty"`
	// BaselineTotals: SavedBytes is measured against what each harness shows
	// by default (BaselineBytes); the uncapped figures sit beside it.
	execwrap.BaselineTotals
}

// Display is the final text of the figures, so no surface formats them again.
type Display struct {
	TokensSaved string `json:"tokens_saved"`
	// TokensSavedShort is the estimate in the CLI token format ("20.7M"), "0" when zero.
	TokensSavedShort string `json:"tokens_saved_short"`
	// ScopeLabel is Scope.Label(): "last 30 days", "this session", "retained log, since 2026-08-01".
	ScopeLabel string `json:"scope_label"`
	Routing    string `json:"routing"`
	Compactor  string `json:"compactor"`
	// Ledger is LedgerLine(Numbers.Ledger, Scope).
	Ledger string `json:"ledger"`
	// Direct is DirectScopeLine(Numbers.Direct, Scope); "" with no direct run.
	Direct string `json:"direct,omitempty"`
}

// Compute returns the Numbers for scope. It is pure: the caller reads the
// telemetry log and the exec log (see ReadExecEvents) and passes them in.
//
// Exec events carry a session only from #433 on. For ScopeSession, an exec
// event with no session belongs to no session and is left out; for the other
// scopes every exec event in the window counts, the direct ones in Direct. Telemetry decisions with no
// session id count in Routing but not in the spawn counts, because
// readout.BuildPanel reads one session at a time.
func Compute(events []telemetry.Event, execEvents []execwrap.Event, scope Scope) Numbers {
	return computeAt(events, execEvents, nil, scope, time.Now())
}

// ComputeWithRetrievals is Compute with explicit retrieval entries, so callers
// and tests can window Retrieval.TS in memory without reading from disk.
func ComputeWithRetrievals(events []telemetry.Event, execEvents []execwrap.Event, retrievals []execwrap.Retrieval, scope Scope) Numbers {
	return computeAt(events, execEvents, retrievals, scope, time.Now())
}

func computeAt(events []telemetry.Event, execEvents []execwrap.Event, retrievals []execwrap.Retrieval, scope Scope, now time.Time) Numbers {
	scopedExec := scopeExec(execEvents, scope, now)
	return computeApplied(events, applyWindowedRetrievals(scopedExec, retrievals, scope, now), scope)
}

// computeApplied is Compute over exec events already scoped and already
// carrying their RetrievedBytes, so a caller that splits one window (per
// harness) applies the retrieval log once.
func computeApplied(events []telemetry.Event, scopedExec []execwrap.Event, scope Scope) Numbers {
	scoped := scopeTelemetry(events, scope)
	n := Numbers{Scope: withSince(scope, scoped, scopedExec)}
	n.Routing = routingForScope(scoped, events, scope)
	n.ModelSwitched, n.EffortChanged, n.Held, n.HeldGuardrail, n.UpshiftNotApplied = countSpawns(scoped)
	hook, direct := splitDirect(scopedExec)
	n.Compactor, n.Direct = compactorTotals(hook, scope.Calibration), compactorTotals(direct, scope.Calibration)
	n.TokensSavedEstimate = readout.TokensSavedEstimate(n.Compactor.Tokens)
	n.workers = workerTokensOf(scoped)
	n.Ledger = ledgerOf(n)
	n.Display = displayOf(n)
	return n
}

// scopeTelemetry keeps the telemetry events of scope.
func scopeTelemetry(events []telemetry.Event, scope Scope) []telemetry.Event {
	switch scope.Kind {
	case ScopeSession:
		var out []telemetry.Event
		for _, ev := range events {
			if scope.SessionHash != "" && ev.SessionID == scope.SessionHash {
				out = append(out, ev)
			}
		}
		return out
	case ScopeDays:
		return telemetry.FilterByDays(events, scope.Days)
	}
	return events
}

// routingForScope computes RoutingTokens over scoped while preserving decision
// and refutation lookup across the day-window boundary when scope.Kind == ScopeDays.
func routingForScope(scoped, all []telemetry.Event, scope Scope) readout.RoutingView {
	if scope.Kind == ScopeDays {
		return readout.RoutingTokensWithLookup(scoped, all)
	}
	return readout.RoutingTokens(scoped)
}

// scopeExec keeps the exec events of scope. A timestamp that does not parse
// is outside every day window (fail-closed, as telemetry.FilterByDays).
func scopeExec(execEvents []execwrap.Event, scope Scope, now time.Time) []execwrap.Event {
	var out []execwrap.Event
	switch scope.Kind {
	case ScopeSession:
		for _, ev := range execEvents {
			if scope.SessionHash != "" && ev.Session == scope.SessionHash {
				out = append(out, ev)
			}
		}
	case ScopeDays:
		if scope.Days <= 0 {
			return execEvents
		}
		cutoff := now.Add(-time.Duration(scope.Days) * 24 * time.Hour)
		for _, ev := range execEvents {
			if t, err := time.Parse(time.RFC3339, ev.TS); err == nil && t.After(cutoff) {
				out = append(out, ev)
			}
		}
	default:
		return execEvents
	}
	return out
}

func displayOf(n Numbers) Display {
	return Display{
		TokensSaved:      readout.TokensSavedEstimateLine(n.TokensSavedEstimate) + " (" + n.Scope.Label() + ": compactor)",
		TokensSavedShort: readout.ShortTokens(n.TokensSavedEstimate),
		ScopeLabel:       n.Scope.Label(),
		Routing:          routingText(n.Routing),
		Compactor:        compactorText(n.Compactor),
		Ledger:           LedgerLine(n.Ledger, n.Scope),
		Direct:           DirectScopeLine(n.Direct, n.Scope),
	}
}

// routingText is one "harness: line" per harness, joined by "; ", never a
// total across harnesses. "" when no spawn has tokens.
func routingText(v readout.RoutingView) string {
	var parts []string
	for _, h := range v.HarnessOrder() {
		if line := v.ByHarness[h].Line(); line != "" {
			parts = append(parts, h+": "+line)
		}
	}
	return strings.Join(parts, "; ")
}
