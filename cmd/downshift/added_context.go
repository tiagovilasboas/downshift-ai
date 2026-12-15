// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// addedContexter is the optional method of a hook answer that carries text
// Downshift puts in the model's context (an advice note, the main-work nudge).
// The adapter only names the source and exposes the text; the shared runners
// below measure and log it, so every harness is netted the same way.
type addedContexter interface {
	AddedContext() (source, text string)
}

// Sources an adapter names in AddedContext, mapped to the ledger entry.
var addedEntries = map[string]string{
	"advice": execwrap.EntryAddedAdvice,
	"nudge":  execwrap.EntryAddedNudge,
}

// recordAddedContext appends one added-context row (bytes and labels only,
// never the text) when out carries text for the model. Fail-open: the hook
// answer is already written, so an append error only counts as a failed ledger
// write.
func recordAddedContext(harness, session string, out any) {
	ac, ok := out.(addedContexter)
	if !ok {
		return
	}
	source, text := ac.AddedContext()
	entry, known := addedEntries[source]
	if !known || text == "" {
		return
	}
	_ = appendAddedRow(entry, harness, session, len(text))
}

// recordHookContext logs the n bytes of a spawn-time hook answer that reached
// the model (wireTap.modelBytes), as one added row: under the source the
// answer names (advice, nudge), else added_route. Nothing when n is 0.
// Fail-open like recordAddedContext.
func recordHookContext(harness, session string, out any, n int) {
	if n <= 0 {
		return
	}
	entry := execwrap.EntryAddedRoute
	if ac, ok := out.(addedContexter); ok {
		if source, text := ac.AddedContext(); text != "" && addedEntries[source] != "" {
			entry = addedEntries[source]
		}
	}
	_ = appendAddedRow(entry, harness, session, n)
}

// appendAddedRow writes the added row of one source. A failed write is counted
// like any other ledger failure (execwrap.RecordLedgerFailure).
func appendAddedRow(entry, harness, session string, n int) error {
	return appendScopedRow(entry, "", harness, session, n)
}

// appendScopedRow is appendAddedRow with the row's Scope label set
// (execwrap.ScopeSpawn on a per-spawn row; "" otherwise).
func appendScopedRow(entry, scope, harness, session string, n int) error {
	return appendLabeledRow(entry, scope, "", harness, session, n)
}

// appendPartRow is appendAddedRow with the row's Part label set
// (execwrap.PartListing on the listing row).
func appendPartRow(entry, part, harness, session string, n int) error {
	return appendLabeledRow(entry, "", part, harness, session, n)
}

// appendLabeledRow writes one added row with its Scope and Part labels.
func appendLabeledRow(entry, scope, part, harness, session string, n int) error {
	now := time.Now()
	path, err := execwrap.EventsPath()
	if err != nil {
		execwrap.RecordLedgerFailure(now)
		return err
	}
	ev := execwrap.AddedEvent(entry, harness, session, n, now)
	ev.Scope, ev.Part = scope, part
	ev.Client = envClient()
	if session != "" {
		ev.Model = execSessionModel(harness, session)
	}
	ev.Writer = writerVersion()
	if err := execwrap.Append(path, ev); err != nil {
		execwrap.RecordLedgerFailure(now)
		return err
	}
	return nil
}

// payloadSession is the hashed session id of a hook payload that names one
// under the session_id key most harnesses share; "" when it names none.
func payloadSession(raw []byte) string {
	var p struct {
		SessionID string `json:"session_id"`
	}
	if json.Unmarshal(raw, &p) != nil {
		return ""
	}
	return telemetry.HashSessionID(p.SessionID)
}
