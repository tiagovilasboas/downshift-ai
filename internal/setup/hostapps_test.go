// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrintHostApps(t *testing.T) {
	home := t.TempDir()
	sel := []Target{{Name: "codex"}, {Name: "kiro"}}
	var b bytes.Buffer
	PrintHostApps(&b, home, sel)
	if b.Len() != 0 {
		t.Fatalf("nothing installed, got %q", b.String())
	}
	if err := os.Mkdir(filepath.Join(home, ".t3"), 0o755); err != nil {
		t.Fatal(err)
	}
	PrintHostApps(&b, home, sel)
	if out := b.String(); !strings.Contains(out, "T3 Code: found; it runs codex with these same hooks") || strings.Contains(out, "claude-code") {
		t.Errorf("want only the selected harness: %q", out)
	}
	b.Reset()
	PrintHostApps(&b, home, []Target{{Name: "kiro"}})
	if b.Len() != 0 {
		t.Errorf("no covered harness selected, got %q", b.String())
	}
}

// A host app must never become a target: its harnesses already carry the
// hooks, and a second wiring would run each of them twice.
func TestHostAppsAreNotTargets(t *testing.T) {
	names := map[string]bool{}
	for _, tg := range Targets {
		names[tg.Name] = true
	}
	for _, app := range hostApps {
		if names[strings.ToLower(strings.ReplaceAll(app.Name, " ", "-"))] {
			t.Errorf("%s is both a host app and a target", app.Name)
		}
		for _, r := range app.Runs {
			if !names[r] {
				t.Errorf("%s runs %q, which is no target", app.Name, r)
			}
		}
	}
}
