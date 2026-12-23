// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDoctor_LastEventIgnoresResolvedAndChildEndedAsDecision(t *testing.T) {
	f := newDoctorFixture(t)
	writeFile(t, filepath.Join(f.home, ".claude", "settings.json"), claudeSettings(f.bin))

	earlier := f.started.Add(-10 * time.Minute).Format(time.RFC3339Nano)
	mid := f.started.Add(-3 * time.Minute).Format(time.RFC3339Nano)
	latest := f.started.Add(-time.Minute).Format(time.RFC3339Nano)
	lines := strings.Join([]string{
		fmt.Sprintf(`{"correlation_id":"d1","timestamp":%q,"harness":"claude-code","source":"hook","requested_model":"opus","final_model":"haiku","verdict":"DOWNSHIFT","outcome":"rewrite_emitted"}`, earlier),
		fmt.Sprintf(`{"correlation_id":"r1","timestamp":%q,"harness":"claude-code","source":"hook","requested_model":"haiku","final_model":"haiku","verdict":"UNKNOWN","outcome":"resolved"}`, mid),
		fmt.Sprintf(`{"correlation_id":"e1","timestamp":%q,"harness":"claude-code","source":"hook","requested_model":"haiku","final_model":"haiku","verdict":"UNKNOWN","outcome":"child_ended"}`, latest),
	}, "\n") + "\n"
	writeFile(t, filepath.Join(f.home, ".downshift", "events.jsonl"), lines)

	c := f.check(t, buildDoctorReport(f.env), "claude-code", "last hook event")
	wantStatus(t, c, doctorOK)
	for _, want := range []string{"1m ago", "DOWNSHIFT (rewrite_emitted, opus -> haiku)"} {
		if !strings.Contains(c.Detail, want) {
			t.Errorf("detail %q misses %q", c.Detail, want)
		}
	}
	for _, bad := range []string{"UNKNOWN (resolved", "UNKNOWN (child_ended"} {
		if strings.Contains(c.Detail, bad) {
			t.Errorf("detail %q must not report %q as last decision", c.Detail, bad)
		}
	}

	// Only resolved/child_ended rows: age is shown, but no last decision.
	onlyLifecycle := strings.Join([]string{
		fmt.Sprintf(`{"correlation_id":"r1","timestamp":%q,"harness":"claude-code","source":"hook","requested_model":"haiku","final_model":"haiku","verdict":"UNKNOWN","outcome":"resolved"}`, mid),
		fmt.Sprintf(`{"correlation_id":"e1","timestamp":%q,"harness":"claude-code","source":"hook","requested_model":"haiku","final_model":"haiku","verdict":"UNKNOWN","outcome":"child_ended"}`, latest),
	}, "\n") + "\n"
	writeFile(t, filepath.Join(f.home, ".downshift", "events.jsonl"), onlyLifecycle)

	c = f.check(t, buildDoctorReport(f.env), "claude-code", "last hook event")
	wantStatus(t, c, doctorOK)
	if !strings.Contains(c.Detail, "1m ago") || strings.Contains(c.Detail, "last decision") {
		t.Errorf("lifecycle-only events must show age without last decision: %q", c.Detail)
	}
}
