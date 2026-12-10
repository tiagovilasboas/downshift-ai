// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"
)

// A machine with the state dir but no harness hook file must not pass.
func TestDoctorNoHooksAnywhereFails(t *testing.T) {
	f := newDoctorFixture(t)
	rep := buildDoctorReport(f.env)
	var c *doctorCheck
	for i := range rep.Checks {
		if rep.Checks[i].ID == "hooks installed" {
			c = &rep.Checks[i]
		}
	}
	if c == nil || c.Status != doctorFail || !strings.Contains(c.Fix, "downshift setup --dry-run") {
		t.Fatalf("want a failing 'hooks installed' check naming setup --dry-run, got %+v", c)
	}
	if rep.OK || rep.Failed == 0 {
		t.Fatalf("report must not be OK: ok=%v failed=%d", rep.OK, rep.Failed)
	}
	if len(rep.NotDetected) == 0 {
		t.Errorf("per-harness detail (not detected) must stay: %v", rep.NotDetected)
	}
	var b bytes.Buffer
	rep.writeText(&b, false, false)
	if !strings.Contains(b.String(), "fix: downshift setup --dry-run") {
		t.Errorf("text lost the fix:\n%s", b.String())
	}
}

// One wired harness is enough, and a --harness run is not judged machine-wide.
func TestDoctorHooksInstalledNotFlagged(t *testing.T) {
	f := newDoctorFixture(t)
	writeFile(t, f.home+"/.claude/settings.json", claudeSettings(f.bin))
	for _, c := range buildDoctorReport(f.env).Checks {
		if c.ID == "hooks installed" {
			t.Fatalf("flagged a machine with hooks: %+v", c)
		}
	}
	g := newDoctorFixture(t)
	g.env.Harness = "claude-code"
	for _, c := range buildDoctorReport(g.env).Checks {
		if c.ID == "hooks installed" {
			t.Fatalf("--harness run must not add it: %+v", c)
		}
	}
}
