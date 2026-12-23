// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package models

import (
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/discovery"
	"github.com/tiagovilasboas/downshift-ai/internal/session"
)

// evidenceRow is the capability data a real source supplied for one id.
type evidenceRow struct {
	tier    string
	efforts []string
}

// sourceRead is what the first source with models returned.
type sourceRead struct {
	source      string
	ids         []string
	meta        map[string]*evidenceRow
	unranked    []string
	skipRecheck map[string]bool
	inherited   map[string]discovery.Inheritance
	writtenAt   time.Time
}

// readSource tries the payload, the discovery cache, session-models.json and,
// last, the hint the orchestrator reported through the MCP server.
// It only reads local files: no network, no process.
func readSource(harness string, opt Options) (sourceRead, bool) {
	if opt.Payload != nil {
		if s, ok := fromList(SourcePayload, session.KnownSession(*opt.Payload)); ok {
			return s, true
		}
		return sourceRead{}, false
	}
	if l := session.LoadDiscoveredSession(harness, opt.Now); l.Known {
		if s, ok := fromList(SourceDiscovery, l); ok {
			s.writtenAt, s.unranked, s.inherited, s.skipRecheck = discoveryEntry(harness, s.ids)
			return s, true
		}
	}
	if s, ok := fromList(SourceFile, session.LoadUserSession(harness)); ok {
		return s, true
	}
	if s, ok := fromList(SourceReported, session.LoadReportedSession(harness, opt.Now)); ok {
		return s, true
	}
	return sourceRead{}, false
}

func fromList(source string, l session.SessionList) (sourceRead, bool) {
	if !l.Known || len(l.IDs) == 0 {
		return sourceRead{}, false
	}
	s := sourceRead{source: source, ids: l.IDs, meta: map[string]*evidenceRow{}}
	for _, m := range l.Metadata {
		s.meta[m.ID] = &evidenceRow{tier: m.Tier, efforts: m.Efforts}
	}
	return s, true
}

// discoveryEntry reads when the cache entry was written, which reported ids
// the catalog could not rank, which took their tier from a model they succeed,
// and which unranked ids must not be re-checked against the native catalog
// (gateway models or models with an explicit provider tier). Ids already
// listed are not repeated as unranked.
func discoveryEntry(harness string, listed []string) (time.Time, []string, map[string]discovery.Inheritance, map[string]bool) {
	path, err := discovery.Path()
	if err != nil {
		return time.Time{}, nil, nil, nil
	}
	e, ok := discovery.ReadEntry(path, harness, time.Now())
	if !ok {
		return time.Time{}, nil, nil, nil
	}
	inherited := map[string]discovery.Inheritance{}
	for _, n := range e.Inherited {
		inherited[n.ID] = n
	}
	skipRecheck := map[string]bool{}
	for _, m := range e.Models {
		if m.Gateway || strings.TrimSpace(m.Tier) != "" {
			skipRecheck[m.ID] = true
		}
	}
	have := map[string]bool{}
	for _, id := range listed {
		have[id] = true
	}
	var extra []string
	for _, id := range e.Unranked {
		if id != "" && !have[id] {
			have[id] = true
			extra = append(extra, id)
		}
	}
	return e.FetchedAt, extra, inherited, skipRecheck
}
