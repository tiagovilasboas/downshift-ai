// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"io"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// panelOptions are the `session --panel` flags that trim the answer.
type panelOptions struct {
	// NoReport skips the 30-day report: no report, compactor or
	// tokens_saved_estimate, and the full logs are not read (the tail only).
	NoReport bool
	// Brief prints a smaller panel: routing fields and the saving line (panelBrief).
	Brief bool
}

// writePanel prints the panel JSON for hash. events is the session tail; the
// full logs are read only when the report is wanted.
func writePanel(events []telemetry.Event, hash string, opt panelOptions, stdout, stderr io.Writer) int {
	return writePanelWithVersion(events, hash, opt, telemetryVersion(), stdout, stderr)
}

func writePanelWithVersion(events []telemetry.Event, hash string, opt panelOptions, ver string, stdout, stderr io.Writer) int {
	view := readout.BuildPanel(events, hash)
	why := accounting.BuildSpawnWhy(events, hash)
	latest, updateAvail := cachedUpdateNotice(ver)
	var out any = panelNoReport{
		PanelView:       view,
		Why:             why,
		Version:         ver,
		Latest:          latest,
		UpdateAvailable: updateAvail,
	}
	if !opt.NoReport {
		// The report's window reads the whole logs; the per-session view is from the tail.
		allEvents, _ := telemetry.ReadEvents()
		execView := readExecView(accounting.Scope{Kind: accounting.ScopeDays, Days: defaultReportDays})
		full := panelWithReport(view, hash, allEvents, execView.Events)
		full.withQuality(execView)
		full.Why = why
		full.WeeklyUsed = weeklyUsed(time.Now())
		full.Version = ver
		full.Latest = latest
		full.UpdateAvailable = updateAvail
		out = full
		if opt.Brief {
			out = briefWithTokens(view, full.TokensSavedEstimate, full.WorkingMemoryLine).withQuality(full.TokensSavedScope, full.DataQuality)
		}
	} else if opt.Brief {
		out = briefOf(view)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		fmt.Fprintf(stderr, "downshift session: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, string(raw))
	return 0
}

// cachedUpdateNotice checks ~/.downshift/latest_release.json (cache-only, zero
// network) and returns (tag, true) when a newer release than current is cached.
// When the cache is missing, expired or older than current, it triggers a throttled detached
// background refresh without blocking.
func cachedUpdateNotice(current string) (string, bool) {
	cache, err := paths.Join("latest_release.json")
	if err != nil {
		return "", false
	}
	if tag, ok := cachedUpdateNoticeFrom(cache, current, time.Now); ok {
		return tag, true
	}
	if _, ok := (latestLookup{CacheFile: cache, Now: time.Now, Installed: current}).cachedLatest(); !ok {
		maybeRefreshLatestCache(cache, time.Now)
	}
	return "", false
}

func cachedUpdateNoticeFrom(cacheFile, current string, now func() time.Time) (string, bool) {
	tag, ok := (latestLookup{CacheFile: cacheFile, Now: now}).cachedLatest()
	if !ok {
		return "", false
	}
	if cmp, comparable := compareVersions(current, tag); !comparable || cmp >= 0 {
		return "", false
	}
	return tag, true
}

// panelNoReport is the panel without the report: the session view plus, per
// spawn, why it changed or not (the routing note as one short cell).
type panelNoReport struct {
	readout.PanelView
	Why []accounting.SpawnWhy `json:"routing_why"`
	// Version is the running binary's version, for the band's brand text.
	Version string `json:"version,omitempty"`
	// Latest is the cached newest release tag when newer than Version.
	Latest string `json:"latest,omitempty"`
	// UpdateAvailable is true when Latest is a newer semver than Version.
	UpdateAvailable bool `json:"update_available,omitempty"`
}

// compactorPanel is the Compactor block of the panel: accounting.Compute's
// Compactor for the session scope (the runs tagged with the session's hashed
// id), since the pane sits beside one session. `downshift report` keeps every
// session and harness.
type compactorPanel struct {
	ByModel              []accounting.ModelNet `json:"by_model,omitempty"`
	AddedBytes           int64                 `json:"added_bytes"`
	RetrievedBytes       int64                 `json:"retrieved_bytes"`
	GrossCutBytes        int64                 `json:"gross_cut_bytes"`
	Scope                string                `json:"scope"`
	Commands             int64                 `json:"commands"`
	Compacted            int64                 `json:"compacted"`
	RawBytes             int64                 `json:"raw_bytes"`
	SavedBytes           int64                 `json:"saved_bytes"`
	EstimatedTokensSaved int64                 `json:"estimated_tokens_saved"`
	TokenEstimate        string                `json:"token_estimate"`
	// SavedBytes is measured against what the harness shows by default;
	// UncappedSavedBytes is the same net against the whole raw output, and
	// Baseline the phrase that names the limit ("" when none is known).
	UncappedSavedBytes int64  `json:"uncapped_saved_bytes,omitempty"`
	Baseline           string `json:"baseline,omitempty"`
	// Families is the per-family breakdown of this session's runs; never null.
	Families []compactorFamilyPanel `json:"families"`
	// Direct is the runs with no session tag in the report window (a direct
	// `downshift compactor -- ...`). The session figures above never include
	// them, so they are shown apart, never dropped and never added in.
	Direct *compactorDirect `json:"direct,omitempty"`
}

// compactorDirect is the untagged Compactor runs of the report window.
type compactorDirect struct {
	Scope                string `json:"scope"`
	Commands             int64  `json:"commands"`
	SavedBytes           int64  `json:"saved_bytes"`
	EstimatedTokensSaved int64  `json:"estimated_tokens_saved"`
	// Line is the ready text: "direct calls, no session: 3, ~1.2k tokens saved".
	Line string `json:"line"`
}

// panelOut is the `session --panel` JSON. The session fields (PanelView), the
// Compactor block and BelowSession are this session only, since the pane sits
// beside one session; Compactor.Direct is the untagged runs of the report
// window. Report and TokensSavedEstimate stay the accounting.Numbers of
// `downshift report` (same window, all sessions, full event and exec logs),
// and TokensSavedScope names that scope.
type panelOut struct {
	readout.PanelView
	Report              accounting.Numbers `json:"report"`
	Compactor           *compactorPanel    `json:"compactor,omitempty"`
	TokensSavedEstimate int64              `json:"tokens_saved_estimate"`
	// WeeklyUsed is, per harness, the weekly limit used percentage it last reported.
	WeeklyUsed map[string]float64 `json:"weekly_used_percent,omitempty"`
	// TokensSavedScope says what TokensSavedEstimate (and Report) cover, so the
	// bar is not read as this session: "last 30 days, all sessions". Direct
	// runs are not in it (Report.Direct, Compactor.Direct).
	TokensSavedScope string `json:"tokens_saved_scope"`
	// TokenRatio is the bytes per token behind every estimated token figure of
	// the panel, and whether it is calibrated on the user's sessions.
	TokenRatio tokencalib.View `json:"token_ratio"`
	// HonorChecked is always false: the panel does not read the transcripts
	// (too heavy for a refreshed view), so post-run cuts count as saved here.
	// HonorHint says where the verified net is.
	HonorChecked bool   `json:"honor_checked"`
	HonorHint    string `json:"honor_hint"`
	// DataQuality is the honor check state and log-read completeness.
	DataQuality accounting.DataQuality `json:"data_quality"`
	// BelowSession is, per harness of this session, the billable tokens that
	// ran below the session model plus the requested-model fallback apart
	// (readout.RoutingTokens). Never summed.
	BelowSession []belowSessionRow `json:"below_session_by_harness"`
	// Efficiency is the `downshift report --json` efficiency block for the
	// report's default window: per harness, never summed, no tokens, no money.
	Efficiency accounting.Efficiency `json:"efficiency"`
	// Why is one entry per spawn: requested model, final model, verdict and
	// reason in one cell. Enums and declared ids only.
	Why               []accounting.SpawnWhy `json:"routing_why"`
	WorkingMemoryLine string                `json:"working_memory_line,omitempty"`
	Skills            map[string]int        `json:"skills,omitempty"`
	AdoptionLine      string                `json:"adoption_line,omitempty"`
	// Version is the running binary's version, for the band's brand text.
	Version string `json:"version,omitempty"`
	// Latest is the cached newest release tag when newer than Version.
	Latest string `json:"latest,omitempty"`
	// UpdateAvailable is true when Latest is a newer semver than Version.
	UpdateAvailable bool `json:"update_available,omitempty"`
}

// panelWithReport builds the panel from the session view and the full logs.
// Report uses the window `downshift report` uses by default; the Compactor
// block and BelowSession use the session scope. With no exec run of the
// session and no direct call there is no Compactor block; with only direct
// calls the block carries them and zero session commands.
func panelWithReport(v readout.PanelView, hash string, events []telemetry.Event, execEvents []execwrap.Event) panelOut {
	cal := loadTokenCalibration()
	scope := accounting.Scope{Kind: accounting.ScopeDays, Days: defaultReportDays, Calibration: cal}
	nums := accounting.Compute(events, execEvents, scope)
	session := accounting.Scope{Kind: accounting.ScopeSession, SessionHash: hash, Calibration: cal}
	out := panelOut{
		PanelView: v, Report: nums, TokensSavedEstimate: nums.TokensSavedEstimate, TokenRatio: cal.View(),
		HonorChecked: false, HonorHint: accounting.HonorUncheckedNote,
		TokensSavedScope: scope.Label() + ", all sessions",
		BelowSession:     belowSessionRows(events, execEvents, session),
		Efficiency:       accounting.BuildEfficiency(events, scope),
	}
	sessionNums := accounting.Compute(events, execEvents, session)
	out.WorkingMemoryLine = accounting.BuildWorkingMemory(sessionNums).Line
	adoption := accounting.BuildAdoption(events, scope)
	if len(adoption.Skills) > 0 {
		out.Skills = adoption.Skills
	}
	if len(adoption.Skills) > 0 || adoption.Plans > 0 || adoption.Delegated > 0 {
		out.AdoptionLine = accounting.AdoptionLine(adoption)
	}
	c := sessionNums.Compactor
	direct := nums.Direct
	out.TokenRatio = sessionNums.Ledger.TokenRatio
	if c.Commands == 0 && direct.Commands == 0 && c.AddedBytes == 0 {
		return out
	}
	out.Compactor = &compactorPanel{ByModel: c.ByModel, AddedBytes: c.AddedBytes, RetrievedBytes: c.RetrievedBytes, GrossCutBytes: c.GrossCutBytes,
		Scope: session.Label(), Commands: c.Commands, Compacted: c.Compacted, RawBytes: c.RawBytes,
		SavedBytes: c.SavedBytes, EstimatedTokensSaved: c.Tokens, TokenEstimate: sessionNums.Ledger.CompactorEstimate,
		UncappedSavedBytes: c.UncappedSavedBytes, Baseline: accounting.BaselineText(c),
		Families: sessionFamilies(execEvents, session),
	}
	if direct.Commands > 0 {
		out.Compactor.Direct = &compactorDirect{
			Scope: scope.Label(), Commands: direct.Commands, SavedBytes: direct.SavedBytes,
			EstimatedTokensSaved: direct.Tokens, Line: accounting.DirectLine(direct),
		}
	}
	return out
}
