// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// hookEventRow is one hook-written decision; verdict DOWNSHIFT is a rewrite.
func hookEventRow(id, harness, verdict string, at time.Time) string {
	outcome, to := "held", "opus"
	if verdict == "DOWNSHIFT" {
		outcome, to = "rewrite_emitted", "haiku"
	}
	return fmt.Sprintf(`{"correlation_id":%q,"timestamp":%q,"harness":%q,"source":"hook","session_id":"s-%s","from_model":"opus","to_model":%q,"requested_model":"opus","final_model":%q,"verdict":%q,"outcome":%q}`,
		id, at.Format(time.RFC3339Nano), harness, id, to, to, verdict, outcome) + "\n"
}

// writeBuriedEvents puts old rows first, then enough claude-code rows to push
// them out of the tail doctor reads for recent evidence, then recent.
func (f *doctorFixture) writeBuriedEvents(t *testing.T, old, recent string) {
	t.Helper()
	var b strings.Builder
	b.WriteString(old)
	for i := 0; b.Len() < int(telemetry.DefaultTailBytes)+(512<<10); i++ {
		b.WriteString(hookEventRow(fmt.Sprintf("c%d", i), "claude-code", "ALLOW", f.started.Add(-time.Hour)))
	}
	b.WriteString(recent)
	writeFile(t, filepath.Join(f.home, ".downshift", "events.jsonl"), b.String())
}

// A harness whose last event lies before the tail is reported with its age,
// not as one whose hook never ran, and it still counts as active.
func TestDoctorLastHookEventFindsEventsPastTail(t *testing.T) {
	f := newDoctorFixture(t)
	installBridge(t, f.home)
	f.writeBuriedEvents(t, hookEventRow("o1", "opencode", "DOWNSHIFT", f.started.Add(-14*24*time.Hour)), "")

	c := f.check(t, buildDoctorReport(f.env), "opencode", "last hook event")
	wantStatus(t, c, doctorWarn)
	if !strings.Contains(c.Detail, "14d ago") {
		t.Errorf("detail = %q, want the age of the last event", c.Detail)
	}
}

// Honor is judged on recent events only: an old honored rewrite must not hide
// that the harness ignores the rewrites Downshift emits now.
func TestDoctorRewriteHonoredIgnoresEventsPastTail(t *testing.T) {
	f := newDoctorFixture(t)
	installBridge(t, f.home)
	old := f.started.Add(-14 * 24 * time.Hour)
	resolved := fmt.Sprintf(`{"correlation_id":"r1","timestamp":%q,"harness":"opencode","source":"hook","session_id":"s-o1","from_model":"haiku","to_model":"haiku","verdict":"UNKNOWN","outcome":"resolved","linked_decision":"o1","rewrite_honored":true}`,
		old.Format(time.RFC3339Nano)) + "\n"
	f.writeBuriedEvents(t, hookEventRow("o1", "opencode", "DOWNSHIFT", old)+resolved,
		hookEventRow("o2", "opencode", "DOWNSHIFT", f.started.Add(-time.Minute)))

	c := f.check(t, buildDoctorReport(f.env), "opencode", "rewrite honored")
	wantStatus(t, c, doctorWarn)
	if !strings.Contains(c.Detail, "0 of 1") {
		t.Errorf("detail = %q, want only the recent rewrite counted", c.Detail)
	}
}

// Keeping every model the orchestrator chose is a valid outcome, not a fault.
func TestDoctorRewriteHonoredWithoutRewriteIsNotAWarning(t *testing.T) {
	f := newDoctorFixture(t)
	installBridge(t, f.home)
	writeFile(t, filepath.Join(f.home, ".downshift", "events.jsonl"),
		hookEventRow("o1", "opencode", "ALLOW", f.started.Add(-time.Minute)))

	c := f.check(t, buildDoctorReport(f.env), "opencode", "rewrite honored")
	wantStatus(t, c, doctorOK)
	if !strings.Contains(c.Detail, "no rewrite") || c.Fix != "" {
		t.Errorf("detail = %q, fix = %q", c.Detail, c.Fix)
	}
}
