// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
	"github.com/tiagovilasboas/downshift-ai/internal/console/shared/command"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// The default stats print one figure per line and point at --detail, which
// still opens with the ledger line.
func TestStatsShort_IsTheDefault(t *testing.T) {
	whyFixtureEnv(t)
	seedCompactorAndQuota(t)
	short := captureStdout(func() { runStats([]string{"--days=0"}) })
	for _, want := range []string{"Downshift · ", "  Tokens saved ", "  Subagents ", "downshift stats --detail"} {
		if !strings.Contains(short, want) {
			t.Errorf("short stats lack %q:\n%s", want, short)
		}
	}
	if strings.Contains(short, "Token ledger") || strings.Contains(short, "$") {
		t.Errorf("short stats print the ledger line or money:\n%s", short)
	}
	if detail := captureStdout(func() { runStats([]string{"--days=0", "--detail"}) }); !strings.HasPrefix(detail, "Token ledger") {
		t.Errorf("--detail lost its first line:\n%s", detail)
	}
}

// The lighter-model share is the one the report prints, per harness; a harness
// with no rankable model gets no line instead of a zero.
func TestStatsShort_LighterModelPerHarness(t *testing.T) {
	belowFixtureEnv(t)
	out := captureStdout(func() { runStats([]string{"--days=0"}) })
	if !strings.Contains(out, "  Lighter model ") || !strings.Contains(out, "77%  claude-code: 1.7k of 2.2k subagent tokens") {
		t.Errorf("lighter-model share missing:\n%s", out)
	}
	if strings.Contains(out, "codex") {
		t.Errorf("codex is unobserved and must not get a share:\n%s", out)
	}
}

// The three columns line up, and a long note continues under itself.
func TestWriteStatsRows_AlignsAndWraps(t *testing.T) {
	var b bytes.Buffer
	writeStatsRows(&b, []statsRow{
		{"Tokens saved", "23.8M", "one two three four five six seven eight"},
		{"Subagents", "9", ""},
	}, 44)
	want := "  Tokens saved  23.8M  one two three four\n" +
		"                       five six seven eight\n" +
		"  Subagents         9\n"
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
	for _, l := range strings.Split(b.String(), "\n") {
		if utf8.RuneCountInString(l) > 44 {
			t.Errorf("line over 44 columns: %q", l)
		}
	}
}

// The console tells a captured command its width; a terminal or nothing at all
// leaves the default, and a nonsense value is ignored.
func TestTerminalWidth_FromTheConsole(t *testing.T) {
	for v, want := range map[string]int{"": defaultTextWidth, "64": 64, "3": defaultTextWidth, "wide": defaultTextWidth} {
		t.Setenv(command.ColumnsEnv, v)
		if got := terminalWidth(&bytes.Buffer{}); got != want {
			t.Errorf("%s=%q: width %d, want %d", command.ColumnsEnv, v, got, want)
		}
	}
}

// A subagent moved to the heaviest model on a doubtful decision is an alarm:
// the short stats say it, and stay silent when there is none.
func TestStatsShort_WarnsAboutFrontierOnDoubt(t *testing.T) {
	ev := telemetry.Event{Harness: "codex", Tier: telemetry.TierFrontier, Outcome: telemetry.OutcomeRewriteEmitted,
		ReasonCodes: []string{telemetry.ReasonClassifierUnconfident}}
	const alarm = "on a doubtful decision"
	for want, events := range map[bool][]telemetry.Event{true: {ev}, false: nil} {
		var b bytes.Buffer
		printStatsShort(&b, accounting.Numbers{}, events, accounting.DataQuality{})
		if got := strings.Contains(b.String(), alarm); got != want {
			t.Errorf("alarm present = %v, want %v:\n%s", got, want, b.String())
		}
	}
}
