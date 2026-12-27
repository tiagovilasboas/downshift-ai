// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry/readout"
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// runStats reads the local event log and prints a savings summary.
// Usage: downshift stats [--days=N | --since=D] [--export]
//
// --days=N           time window in days (default 30; 0 = all time)
// --since=D          look back window: 24h, 7d, 2w (alternative to --days)
// --export           print a pasteable JSON summary for multi-user evidence
// --by-harness       Markdown review table: spawns, tier, effort and linked tokens per harness
// --recalibrate      measure bytes per token on your session logs now and cache it
func runStats(args []string) int {
	opts := readout.StatsOptions{Days: 30}
	export, recalibrate := false, false
	byHarness := false
	daysSet, sinceSet := false, false
	for _, arg := range joinValueFlags(args, "--days", "--since") {
		switch {
		case arg == "--export":
			export = true
		case arg == "--by-harness":
			byHarness = true
		case arg == "--detail":
			opts.Detail = true
		case arg == "--recalibrate":
			recalibrate = true
		case strings.HasPrefix(arg, "--days=") && len(arg) > len("--days="):
			n, err := parseDaysFlag(strings.TrimPrefix(arg, "--days="))
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				return 2
			}
			opts.Days, daysSet = n, true
		case strings.HasPrefix(arg, "--since="):
			val := strings.TrimPrefix(arg, "--since=")
			d, err := parseSinceDays(val)
			if err != nil {
				fmt.Fprintf(os.Stderr, "invalid --since value: %s\n", val)
				return 2
			}
			opts.Days, sinceSet = d, true
		default:
			fmt.Fprintf(os.Stderr, "unknown flag: %s\n", arg)
			return 2
		}
	}
	if daysSet && sinceSet {
		fmt.Fprintln(os.Stderr, "stats: --days and --since cannot be combined")
		return 2
	}

	if recalibrate {
		home, _ := os.UserHomeDir()
		fmt.Fprintln(os.Stdout, "Token ratio: "+tokenCalibrationText(refreshTokenCalibration(home, true)))
	}
	events, err := telemetry.ReadEvents()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading event log: %v\n", err)
		return 1
	}
	if byHarness {
		readout.PrintCuration(os.Stdout, readout.BuildCuration(telemetry.FilterByDays(events, opts.Days)))
		return 0
	}

	// The token ledger comes from the shared accounting layer, over the same
	// window as the routing figures below.
	statsScope := accounting.Scope{Kind: accounting.ScopeDays, Days: opts.Days, Calibration: loadTokenCalibration()}
	view := readExecView(statsScope)
	execEvents := view.Events
	nums := accounting.Compute(events, execEvents, statsScope)

	if export {
		sum := readout.ExportSummary(events, opts.Days, time.Now().UTC())
		out, err := json.MarshalIndent(statsExport{Summary: sum, TokenLedger: nums.Ledger, DataQuality: view.Quality(nums.Scope.Label())}, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "error exporting summary: %v\n", err)
			return 1
		}
		fmt.Println(string(out))
		return 0
	}
	if len(events) == 0 && nums.Compactor.Commands == 0 && nums.Direct.Commands == 0 {
		fmt.Fprintln(os.Stderr, "no events recorded yet: spawn a subagent in a new harness session, or run `downshift doctor` to check the hooks.")
		return 0
	}
	if !opts.Detail {
		printStatsShort(os.Stdout, nums, telemetry.FilterByDays(events, opts.Days), view.Quality(nums.Scope.Label()))
		return 0
	}
	fmt.Fprintln(os.Stdout, nums.Display.Ledger)
	if line := accounting.WorkersLine(nums.Ledger.Workers); line != "" {
		fmt.Fprintln(os.Stdout, line)
	}
	netLine := accounting.NetArithmeticText(nums.Compactor)
	if netLine != "" {
		netLine = "Net: " + netLine
	}
	for _, line := range []string{accounting.CompactorScopeLine(nums.Compactor, nums.Scope), netLine, nums.Display.Direct} {
		if line != "" {
			fmt.Fprintln(os.Stdout, line)
		}
	}
	view.printNotes(os.Stdout, nums.Scope.Label())
	fmt.Fprintln(os.Stdout, accounting.AdoptionLine(accounting.BuildAdoption(events, accounting.Scope{Kind: accounting.ScopeDays, Days: opts.Days})))
	if line := accounting.ToolHabitsLine(accounting.BuildToolHabits(execEvents, statsScope, time.Now())); line != "" {
		fmt.Fprintln(os.Stdout, line)
	}
	if len(events) > 0 {
		readout.PrintStats(events, opts, os.Stdout)
		if n := telemetry.RotatedBackupCount(); n > 0 {
			fmt.Fprintf(os.Stdout, "Note: %d rotated log backup(s) next to events.jsonl are included in these totals (up to 64 MiB).\n", n)
			telemetry.PrintBackupLine(os.Stdout)
		}
	}
	return 0
}

// statsExport is the `stats --export` JSON: the telemetry summary with its
// keys as before, plus the token ledger every surface shares.
type statsExport struct {
	readout.Summary
	TokenLedger accounting.Ledger `json:"token_ledger"`
	// DataQuality is the honor check state and the log-read completeness.
	DataQuality accounting.DataQuality `json:"data_quality"`
}
