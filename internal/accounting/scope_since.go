// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// withSince sets Scope.Since on a whole-log scope to the date of the oldest
// telemetry or exec row it covers, so "all time" reads as what it is: the
// retained log, which rotation trims. A windowed or session scope is returned
// as it is.
func withSince(scope Scope, events []telemetry.Event, exec []execwrap.Event) Scope {
	if scope.Kind == ScopeSession || (scope.Kind == ScopeDays && scope.Days > 0) {
		return scope
	}
	var oldest time.Time
	note := func(ts string) {
		if t, err := time.Parse(time.RFC3339, ts); err == nil && (oldest.IsZero() || t.Before(oldest)) {
			oldest = t
		}
	}
	for _, ev := range events {
		note(ev.Timestamp)
	}
	for _, ev := range exec {
		note(ev.TS)
	}
	if !oldest.IsZero() {
		scope.Since = oldest.UTC().Format("2006-01-02")
	}
	return scope
}

// ScopeExec keeps the exec rows inside scope, the window Compute totals.
func ScopeExec(evs []execwrap.Event, scope Scope, now time.Time) []execwrap.Event {
	return scopeExec(evs, scope, now)
}
