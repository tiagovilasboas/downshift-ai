// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

func TestDoctor_HistoricalSessionCannotProveCurrentHost(t *testing.T) {
	f := newDoctorFixture(t)
	for _, age := range []time.Duration{0, time.Minute, 8 * 24 * time.Hour} {
		var detail string
		var events []telemetry.Event
		if age != 0 {
			events = []telemetry.Event{{Timestamp: f.started.Add(-age).Format(time.RFC3339Nano), SessionID: "recorded-session", Verdict: "OK", Outcome: "allow"}}
		}
		checkLastEvent(func(_, _, d, _ string) { detail = d }, f.env, "codex", events, 0, "")
		if !strings.Contains(detail, "session not verified") {
			t.Fatalf("age %s: historical event claimed current host proof: %q", age, detail)
		}
	}
}

func (f *doctorFixture) writeDecision(t *testing.T, age time.Duration, verdict, outcome, from, to string) {
	t.Helper()
	ts := f.started.Add(-age).Format(time.RFC3339Nano)
	line := fmt.Sprintf(`{"correlation_id":"d1","timestamp":%q,"harness":"claude-code","source":"hook","requested_model":%q,"final_model":%q,"verdict":%q,"outcome":%q}`, ts, from, to, verdict, outcome)
	writeFile(t, filepath.Join(f.home, ".downshift", "events.jsonl"), line+"\n")
}

func TestDoctor_LastEventNamesTheDecision(t *testing.T) {
	f := newDoctorFixture(t)
	writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), claudeSettings(f.bin))

	f.writeDecision(t, 5*time.Minute, "DOWNSHIFT", "rewrite_emitted", "opus", "haiku")
	c := f.check(t, buildDoctorReport(f.env), "claude-code", "last hook event")
	wantStatus(t, c, doctorOK)
	for _, want := range []string{"5m ago", "current session not verified", "DOWNSHIFT", "rewrite_emitted", "opus -> haiku"} {
		if !strings.Contains(c.Detail, want) {
			t.Errorf("detail %q misses %q", c.Detail, want)
		}
	}

	// A held spawn keeps the model, so no arrow is shown.
	f.writeDecision(t, time.Minute, "OK", "allow", "haiku", "haiku")
	c = f.check(t, buildDoctorReport(f.env), "claude-code", "last hook event")
	if strings.Contains(c.Detail, "->") || !strings.Contains(c.Detail, "allow") {
		t.Errorf("an unchanged model must not show an arrow: %q", c.Detail)
	}
}

func TestDoctor_LastEventIgnoresUsageRowsAsDecision(t *testing.T) {
	f := newDoctorFixture(t)
	writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), claudeSettings(f.bin))
	f.writeDecision(t, time.Minute, "OK", "usage", "haiku", "haiku")
	c := f.check(t, buildDoctorReport(f.env), "claude-code", "last hook event")
	if strings.Contains(c.Detail, "last decision") {
		t.Errorf("a usage row is not a decision: %q", c.Detail)
	}
}

func TestDoctor_QuotaSourceStaleness(t *testing.T) {
	for _, tc := range []struct {
		name       string
		expiredAgo time.Duration // storeQuota observes one minute before expiry
		required   bool
		want       string
		wantFix    bool
		wantSub    string // expected detail substring
	}{
		{"fresh", -time.Minute, false, doctorOK, false, ""},
		{"exactly at the limit", 14 * time.Minute, false, doctorOK, false, ""},
		{"just past the limit", 15 * time.Minute, false, doctorWarn, true, "holds model rewrites"},
		{"abandoned idle nine days", 9 * 24 * time.Hour, false, doctorOK, false, "idle and ignored by the quota gate"},
		{"abandoned in required mode", 9 * 24 * time.Hour, true, doctorWarn, true, "holds model rewrites"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoctorFixture(t)
			writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), claudeSettings(f.bin))
			f.storeQuota(t, tc.expiredAgo)
			if tc.required {
				t.Setenv("DOWNSHIFT_QUOTA_MODE", "required")
				f.env.Getenv = func(k string) string {
					if k == "DOWNSHIFT_QUOTA_MODE" {
						return "required"
					}
					return ""
				}
			}
			c := f.check(t, buildDoctorReport(f.env), "claude-code", "quota source")
			wantStatus(t, c, tc.want)
			if tc.wantFix && (!strings.Contains(c.Detail, "freshness limit") || !strings.Contains(c.Detail, "15m") || !strings.Contains(c.Fix, "interactive terminal") || !strings.Contains(c.Fix, "claude -p")) {
				t.Errorf("stale detail/fix should state age, limit and why the statusline never refreshed: %q / %q", c.Detail, c.Fix)
			}
			if !tc.wantFix && c.Fix != "" {
				t.Errorf("non-warning quota source must not emit a fix: %q", c.Fix)
			}
			if tc.wantSub != "" && !strings.Contains(c.Detail, tc.wantSub) {
				t.Errorf("detail must contain %q: %q", tc.wantSub, c.Detail)
			}
			if strings.Contains(c.Detail, "runs on a stale reading") {
				t.Errorf("the gate never routes on a stale reading: %q", c.Detail)
			}
		})
	}
}

func TestDoctor_QuotaSource(t *testing.T) {
	f := newDoctorFixture(t)
	writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), claudeSettings(f.bin))
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "none.json"))

	c := f.check(t, buildDoctorReport(f.env), "claude-code", "quota source")
	wantStatus(t, c, doctorOK)
	if !strings.Contains(c.Detail, "none yet") {
		t.Errorf("detail = %q", c.Detail)
	}

	f.storeQuota(t, -time.Hour) // still valid for another hour
	c = f.check(t, buildDoctorReport(f.env), "claude-code", "quota source")
	wantStatus(t, c, doctorOK)
	if !strings.Contains(c.Detail, "claude-statusline") {
		t.Errorf("the source should be named: %q", c.Detail)
	}
}

func TestDoctor_LastEventCountsOnlyHookSource(t *testing.T) {
	const fix = "restart codex"
	for _, tc := range []struct {
		name   string
		source string
		hasEv  bool
		age    time.Duration
		want   string
		detail string
		fixHas string
	}{
		{"recent hook event", "hook", true, time.Minute, doctorOK, "1m ago", ""},
		{"only cli event", "cli", true, time.Minute, doctorWarn, "no hook-written event", fix},
		{"only git acceptance event", "git", true, time.Minute, doctorWarn, "other sources", fix},
		{"no events", "", false, 0, doctorWarn, "none in the event log yet", fix},
		{"stale hook event", "hook", true, 8 * 24 * time.Hour, doctorWarn, "older than 7 days", fix},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoctorFixture(t)
			var events []telemetry.Event
			if tc.hasEv {
				events = []telemetry.Event{{Timestamp: f.started.Add(-tc.age).Format(time.RFC3339Nano), Harness: "codex", Source: tc.source, Verdict: "OK", Outcome: "allow"}}
			}
			var hook, other []telemetry.Event
			for _, ev := range events {
				if ev.Source == "hook" {
					hook = append(hook, ev)
				} else {
					other = append(other, ev)
				}
			}
			var status, detail, gotFix string
			checkLastEvent(func(_, s, d, x string) { status, detail, gotFix = s, d, x }, f.env, "codex", hook, len(other), "")
			if status != tc.want || !strings.Contains(detail, tc.detail) || !strings.Contains(gotFix, tc.fixHas) {
				t.Fatalf("status %q detail %q fix %q; want %q containing %q / %q", status, detail, gotFix, tc.want, tc.detail, tc.fixHas)
			}
		})
	}
}

func TestDoctor_InactiveWiredHarnessesCollapsedWithoutWarnings(t *testing.T) {
	f := newDoctorFixture(t)
	useSessionList(t, "claude-code", "claude-haiku-4-5", "claude-sonnet-4-5", "claude-opus-4-5")
	writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), claudeSettings(f.bin))
	writeFile(t, filepath.Join(f.home, ".codex", "hooks.json"),
		fmt.Sprintf(`{"hooks":{"PreToolUse":[{"matcher":"x","hooks":[{"type":"command","command":"%s codex"}]}]}}`, f.bin))
	f.writeEvents(t, filepath.Join(f.home, ".downshift"), time.Hour, true)

	rep := buildDoctorReport(f.env)
	if rep.Warnings != 0 || rep.Failed != 0 {
		t.Fatalf("inactive wired harness emitted warnings/failures: failed=%d warnings=%d checks=%+v", rep.Failed, rep.Warnings, rep.Checks)
	}
	if len(rep.Inactive) != 1 || rep.Inactive[0] != "codex" {
		t.Fatalf("Inactive = %v, want [codex]", rep.Inactive)
	}
	var out bytes.Buffer
	rep.writeText(&out, false, false)
	if !strings.Contains(out.String(), "wired, inactive (no events in 30d; --harness NAME to check): codex") {
		t.Errorf("text output missing inactive summary:\n%s", out.String())
	}

	// Explicit --harness still runs full checks on the inactive harness.
	f.env.Harness = "codex"
	repCodex := buildDoctorReport(f.env)
	wantStatus(t, f.check(t, repCodex, "codex", "last hook event"), doctorWarn)
}

func TestDoctor_ExecEventsPreventFalseInactiveStatus(t *testing.T) {
	f := newDoctorFixture(t)
	useSessionList(t, "claude-code", "claude-haiku-4-5", "claude-sonnet-4-5", "claude-opus-4-5")
	writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), claudeSettings(f.bin))
	writeFile(t, filepath.Join(f.home, ".codex", "hooks.json"),
		fmt.Sprintf(`{"hooks":{"PreToolUse":[{"matcher":"x","hooks":[{"type":"command","command":"%s codex"}]}]}}`, f.bin))
	f.writeEvents(t, filepath.Join(f.home, ".downshift"), time.Hour, true)

	// Recent exec-events.jsonl rows for codex mark codex active, whereas
	// stale (>30d), "direct", "unknown", and empty harnesses do not.
	recentTS := f.started.Add(-2 * time.Hour).Format(time.RFC3339)
	staleTS := f.started.Add(-31 * 24 * time.Hour).Format(time.RFC3339)
	execLines := []string{
		fmt.Sprintf(`{"ts":%q,"family":"go_test","raw_bytes":1000,"emitted_bytes":200,"exit_class":"zero","compacted":true,"harness":"codex","entry":"direct"}`, recentTS),
		fmt.Sprintf(`{"ts":%q,"family":"go_test","raw_bytes":1000,"emitted_bytes":200,"exit_class":"zero","compacted":true,"harness":"kiro","entry":"direct"}`, staleTS),
		fmt.Sprintf(`{"ts":%q,"family":"go_test","raw_bytes":1000,"emitted_bytes":200,"exit_class":"zero","compacted":true,"harness":"direct"}`, recentTS),
		fmt.Sprintf(`{"ts":%q,"family":"go_test","raw_bytes":1000,"emitted_bytes":200,"exit_class":"zero","compacted":true,"harness":"unknown"}`, recentTS),
		fmt.Sprintf(`{"ts":%q,"family":"go_test","raw_bytes":1000,"emitted_bytes":200,"exit_class":"zero","compacted":true,"harness":""}`, recentTS),
	}
	writeFile(t, filepath.Join(f.home, ".downshift", "exec-events.jsonl"), strings.Join(execLines, "\n")+"\n")

	active := activeHarnesses(f.env, nil)
	if !active["codex"] {
		t.Fatalf("expected codex to be marked active from recent exec-events.jsonl: %v", active)
	}
	for _, ignored := range []string{"kiro", "direct", "unknown", ""} {
		if active[ignored] {
			t.Errorf("harness %q should not be marked active: %v", ignored, active)
		}
	}

	rep := buildDoctorReport(f.env)
	for _, h := range rep.Inactive {
		if h == "codex" {
			t.Fatalf("codex should not be listed as inactive when exec-events.jsonl has recent activity: %v", rep.Inactive)
		}
	}
}

func TestDoctor_OrphanedScoresNotice(t *testing.T) {
	f := newDoctorFixture(t)
	scoresPath := filepath.Join(f.home, ".downshift", "scores.json")
	writeFile(t, scoresPath, `{}`)
	old := f.started.Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(scoresPath, old, old); err != nil {
		t.Fatal(err)
	}

	rep := buildDoctorReport(f.env)
	c := f.check(t, rep, "", "orphaned scores")
	wantStatus(t, c, doctorOK)
	if !strings.Contains(c.Detail, "retired") || !strings.Contains(c.Detail, "safe to remove") {
		t.Errorf("unexpected orphaned scores detail: %q", c.Detail)
	}

	// Fresh scores.json (<= 7d) stays quiet.
	recent := f.started.Add(-2 * 24 * time.Hour)
	if err := os.Chtimes(scoresPath, recent, recent); err != nil {
		t.Fatal(err)
	}
	rep = buildDoctorReport(f.env)
	for _, c := range rep.Checks {
		if c.ID == "orphaned scores" {
			t.Errorf("recent scores.json should not trigger notice: %+v", c)
		}
	}
}
