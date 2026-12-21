// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// A harness used 15 days ago stays active even when a busier one wrote more
// than the old 2 MiB tail since: the scan covers the 30-day window.
func TestMarkActiveExecHarnesses_CoversWindowPastTail(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", dir)
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	row := func(ts time.Time, h string) string {
		return fmt.Sprintf(`{"ts":%q,"family":"go_test","raw_bytes":1000,"emitted_bytes":200,"exit_class":"zero","compacted":true,"harness":%q}`,
			ts.Format(time.RFC3339Nano), h) + "\n"
	}
	var b strings.Builder
	b.WriteString(row(now.Add(-40*24*time.Hour), "kiro"))
	b.WriteString(row(now.Add(-15*24*time.Hour), "codex"))
	for b.Len() < int(telemetry.DefaultTailBytes)+(512<<10) {
		b.WriteString(row(now.Add(-time.Hour), "claude-code"))
	}
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != dir {
		t.Fatalf("events path %s outside the test state dir", path)
	}
	active := map[string]bool{}
	markActiveExecHarnesses(active, now)
	if !active["codex"] || !active["claude-code"] {
		t.Fatalf("codex (15 days) and claude-code must be active: %v", active)
	}
	if active["kiro"] {
		t.Fatalf("kiro (40 days) must stay inactive: %v", active)
	}
}
