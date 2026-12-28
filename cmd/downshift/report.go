// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"io"
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/mainwork"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// defaultReportDays is the window `downshift report` uses without --days. The
// Agents panel uses the same window, so both read this one constant.
const defaultReportDays = 30

// runReport prints the routed spawns: billable tokens per completed task, the
// share on a lower tier, and the rework rate and rework per verdict. It only
// reads the event log.
func runReport(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "clear" {
		return runReportClear(args[1:], os.Stdin, stdout, stderr, time.Now())
	}
	days := defaultReportDays
	asJSON, asText, full := false, false, false
	args = joinValueFlags(args, "--days", "--since")
	var periods periodsRequest
	daily, history, daysSet, sinceSet := false, false, false, false
	for _, arg := range args {
		switch {
		case arg == "--daily":
			daily = true
		case arg == "--history":
			history = true
		case strings.HasPrefix(arg, "--by="):
			periods.per = strings.TrimPrefix(arg, "--by=")
		case arg == "--json":
			asJSON = true
		case arg == "--text":
			asText = true
		case arg == "--full":
			full = true
		case arg == "--markdown":
			// The default since the report became markdown; kept so old calls work.
		case strings.HasPrefix(arg, "--days="):
			n, err := parseDaysFlag(strings.TrimPrefix(arg, "--days="))
			if err != nil {
				fmt.Fprintf(stderr, "%v\n", err)
				return 2
			}
			days, daysSet = n, true
		case strings.HasPrefix(arg, "--since="):
			val := strings.TrimPrefix(arg, "--since=")
			d, err := parseSinceDays(val)
			if err != nil {
				fmt.Fprintf(stderr, "invalid --since value: %s\n", val)
				return 2
			}
			days, sinceSet = d, true
		default:
			fmt.Fprintf(stderr, "unknown flag: %s\nusage: downshift report [--days=N | --since=D] [--json|--text] [--full] [--daily | --history [--by=day|week]]\n", arg)
			return 2
		}
	}
	if daysSet && sinceSet {
		fmt.Fprintln(stderr, "report: --days and --since cannot be combined")
		return 2
	}
	if daily || history || periods.per != "" {
		req, msg := resolvePeriods(daily, history, periods.per, days, daysSet || sinceSet)
		if msg != "" {
			fmt.Fprintln(stderr, msg)
			return 2
		}
		return runReportPeriods(req, asJSON, stdout, stderr, time.Now())
	}

	events, err := telemetry.ReadEvents()
	if err != nil {
		fmt.Fprintf(stderr, "error reading event log: %v\n", err)
		return 1
	}

	// The exec log is read as a whole and windowed by accounting.Compute, so the
	// routing and the Compactor share the --days window.
	view := readRawExecView(accounting.Scope{Kind: accounting.ScopeDays, Days: days})
	execEvents := view.Events
	// Post-run cuts the harness did not show the model are not savings: the
	// report checks them against the transcripts and caches the verdicts
	// (withHonorChecked), which stats, session, the panel and export read back:
	// the transcript read itself is too heavy for a refreshed panel.
	var honorNote honorReadNote
	execEvents = checkPostRunCuts(execEvents, days, time.Now(), &honorNote)
	// A final verdict an earlier report cached stands over a check that could
	// not read the transcript this time, so a failed read never flips the net.
	execEvents = accounting.KeepFinalVerdicts(execEvents, accounting.LoadHonorCache())
	honorNote.print(stderr)
	view = view.withHonorChecked(execEvents, days)
	_ = accounting.MarkHonorFull(honorNote.full) // a failed write only costs the next report a full read
	view.printReadNote(stderr)
	scope := accounting.Scope{Kind: accounting.ScopeDays, Days: days, Calibration: loadTokenCalibration()}
	nums := accounting.Compute(events, execEvents, scope)
	scope = nums.Scope // carries Since, so "retained log, since <date>" is truthful

	data := buildReportOut(events, execEvents, nums, days, scope)
	data.DataQuality = view.Quality(nums.Scope.Label())
	honorNote.applyTo(&data.DataQuality)
	if home, err := os.UserHomeDir(); err == nil {
		cache := newFixedSessionCache()
		data.ToolDeny = toolDenyEstimates(home, days, time.Now(), scope.Calibration, cache)
		data.OwnContext = ownContextEstimates(home, days, time.Now(), scope.Calibration, cache)
		fillReportNextSteps(&data, events, execEvents, days, home, cache)
		cache.disk.save(time.Now())
	}
	data.Headline = buildReportHeadline(data)

	if styledReportWanted && !asJSON && !asText {
		if err := showStyledReport(styledReportData(data, events, days, scope)); err == nil {
			return 0
		}
	}
	if asJSON {
		out, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "error encoding report: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, string(out))
		return 0
	}

	if !full {
		printShortReport(stdout, data, scope.Label(), asText)
		return 0
	}
	if !asText {
		printReportMarkdown(stdout, data, scope.Label())
		return 0
	}

	// The Compactor leads: it runs on every harness and OS with no
	// model-rewrite channel, so it carries no platform risk. Per harness, in
	// tokens, from the same exec-log rows the routing table reuses below.
	if line := data.Headline.Line(); line != "" {
		fmt.Fprintf(stdout, "%s\n\n", line)
	}
	fmt.Fprintf(stdout, "%s\n\n", reportBuildLine(data.Version, data.Commit))
	printSummaryText(stdout, data.Summary, scope, data.Numbers.Ledger.CompactorEstimate)
	printAddedNotes(stdout, data.DataQuality, "%s\n\n")
	printNextStepsText(stdout, data)

	// The routed row, the rework per verdict, the plan lens and the per-harness
	// completion lines are the canonical report; telemetry owns their wording
	// (the tests read those strings), so delegate instead of reprinting them.
	readout.PrintSegmentedReport(stdout, events, days)

	// Compactor savings are produced outside the event log, so they are
	// appended here rather than inside readout.PrintReport.
	fmt.Fprintf(stdout, "\n📦 COMPACTOR (%s; all harnesses and direct runs added)\n", nums.Scope.Label())
	fmt.Fprintf(stdout, "   %s\n", nums.Display.Compactor)
	if line := accounting.NetArithmeticText(nums.Compactor); line != "" {
		fmt.Fprintf(stdout, "   Net: %s\n", line)
	}
	for _, e := range data.ToolDeny {
		fmt.Fprintf(stdout, "   %s\n", toolDenyText(e))
	}
	printOwnContextText(stdout, data)
	printCompactionDetailText(stdout, data.CompactionDetail)
	printEfficiencyText(stdout, data.Efficiency)
	printOutcomeOriginText(stdout, data.Report.OutcomeMatrix)

	// The routing note and the quota per harness: added sections, built from
	// the same events and window, with no money in either.
	printRoutingWhy(stdout, data.WhySpawnsChanged)
	printMainWork(stdout, data.MainSessionWork, scope.Label())
	printLimitDraw(stdout, data.LimitDraw, false)
	printQuotaByHarness(stdout, data.TokensByHarness, scope)
	fmt.Fprintf(stdout, "\n%s\n", accounting.AdoptionLine(data.Adoption))

	return 0
}

// reportOut is the `--json` report: the comparison and its keys as before,
// plus the Numbers every surface shares.
type reportOut struct {
	// DataQuality says how far the totals can be trusted: the honor check state
	// and the completeness of the log read.
	DataQuality accounting.DataQuality `json:"data_quality"`
	// Headline is the one-line net answer printed first; absent without a Compactor run.
	Headline *reportHeadline `json:"headline,omitempty"`
	// Version and Commit name the binary that built the report, the same
	// values `downshift version` prints.
	Version string `json:"version"`
	Commit  string `json:"commit,omitempty"`
	readout.Report
	// Summary is the head of the report: the per-harness compaction table for the window.
	Summary        []paneRow               `json:"summary_by_harness"`
	Numbers        accounting.Numbers      `json:"numbers"`
	CurrentHarness string                  `json:"current_harness,omitempty"`
	ByHarness      []readout.HarnessReport `json:"by_harness,omitempty"`
	// WhySpawnsChanged is the routing note per harness; TokensByHarness is, per
	// harness, the routing tokens and the quota used (never summed).
	WhySpawnsChanged accounting.RoutingWhy      `json:"why_spawns_changed"`
	TokensByHarness  []accounting.HarnessTokens `json:"tokens_by_harness"`
	// CompactionByHarness is the leading section's data: per harness, the
	// Compactor tokens only (tokens, no money). Printed once, here.
	CompactionByHarness []compactionRow `json:"compaction_by_harness"`
	// CompactionDetail is, per harness, the Compactor by family, why runs were
	// not compacted and why the hook left commands unwrapped.
	CompactionDetail accounting.CompactionDetail `json:"compaction_detail"`
	// MainSessionWork is the mechanical work the main session did itself, one
	// row per harness (observed false: the harness sends no per-tool event).
	MainSessionWork []mainwork.HarnessRow `json:"main_session_work"`
	// Efficiency is, per harness, the premium capacity preserved, the spawns by
	// the tier they ran on and the rework (counts and shares, no tokens, no money).
	Efficiency accounting.Efficiency `json:"efficiency"`
	// LimitDraw is the limit ledger: points drawn per window and, roughly, by
	// which sessions.
	LimitDraw limitDrawReport `json:"limit_draw"`
	// Adoption is the MCP plan and delegate calls over the window (counts only).
	Adoption accounting.Adoption `json:"adoption"`
	// ToolDeny is, per harness with a tool deny switch, the estimated cache
	// reads the denied tools avoided. Estimated, never in a total.
	ToolDeny []accounting.ToolDenyEstimate `json:"tool_deny_estimated"`
	// OwnContext is the other side: what Downshift's own definitions in context
	// cost, as estimated cache reads. Never in a total.
	OwnContext []accounting.OwnContextEstimate `json:"own_context_estimated"`
	// NextSteps is the ranked Next steps block (next_steps.go); partial when a
	// source was read only in part.
	NextSteps        []accounting.NextStep `json:"next_steps"`
	NextStepsPartial bool                  `json:"next_steps_partial"`
	// NextStepsFacts says how fresh the context-log facts behind the tool and
	// MCP steps are: logs read now, logs taken from the per-log cache.
	NextStepsFacts *nextStepsFacts `json:"next_steps_facts,omitempty"`
	// FollowedSteps is the Steps you followed block (next_steps_followed.go):
	// shown steps that stopped applying, their own metric before and after.
	FollowedSteps []accounting.FollowedStep `json:"followed_steps"`
}

// buildReportOut assembles every section of the report from the logs, for
// days and scope. Pure apart from reading the quota and main-work files.
func buildReportOut(events []telemetry.Event, execEvents []execwrap.Event, nums accounting.Numbers, days int, scope accounting.Scope) reportOut {
	rep := readout.BuildReport(events, days)
	rep.SetCompactor(nums.Compactor.SavedBytes, nums.Compactor.Tokens)
	currentHarness, segments := readout.SegmentReports(events, days)
	why := accounting.BuildRoutingWhy(events, scope)
	mainWork := mainWorkRows(days, time.Now())
	skips, _ := accounting.ReadSkipEvents()
	detail := accounting.BuildCompactionDetail(execEvents, skips, scope, time.Now())
	efficiency := accounting.BuildEfficiency(events, scope)
	perHarness := accounting.TokensByHarness(events, execEvents, scope, quotaByHarness(time.Now()))

	version, commit := currentBuild()
	return reportOut{
		Version: version, Commit: commit,
		Report: rep, Numbers: nums, CurrentHarness: currentHarness, ByHarness: segments,
		WhySpawnsChanged: why, TokensByHarness: perHarness, CompactionByHarness: compactionRows(perHarness),
		MainSessionWork: mainWork, CompactionDetail: detail, Efficiency: efficiency,
		Adoption:  accounting.BuildAdoption(events, scope),
		LimitDraw: buildLimitDraw(time.Now()),
		Summary:   buildPaneRows(events, execEvents, scope),
		ToolDeny:  []accounting.ToolDenyEstimate{}, OwnContext: []accounting.OwnContextEstimate{},
	}
}
