// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/installcount"
)

func TestInstallCountIsAcceptedInSetupAndStaysOff(t *testing.T) {
	home := t.TempDir()
	o := Options{Home: home, Count: CountOn}
	run := func(answer string) string {
		t.Helper()
		var out bytes.Buffer
		o.In, o.Out, o.Err = strings.NewReader(answer), &out, &out
		plans := []Plan{}
		if p, ok := planInstallCount(o); ok {
			plans = append(plans, p)
		}
		ApplyPlans(o, plans)
		return out.String()
	}
	out := run("n\n")
	if !strings.Contains(out, installcount.URL) || !strings.Contains(out, "--no-count") {
		t.Errorf("the diff must say where the id goes and how to turn it off:\n%s", out)
	}
	if installcount.ID(o.StatePath()) != "" {
		t.Fatal("declined: must not count")
	}
	out = run("y\n")
	id := installcount.ID(o.StatePath())
	if id == "" || !strings.Contains(out, id) {
		t.Fatalf("accepted id %q must be the one shown:\n%s", id, out)
	}
	if out := run("y\n"); out != "" || installcount.ID(o.StatePath()) != id {
		t.Errorf("an answered install is not asked again:\n%s", out)
	}
	o.Count = CountOff
	run("y\n")
	o.Count = CountOn
	if out := run("y\n"); out != "" || installcount.ID(o.StatePath()) != "" {
		t.Errorf("--no-count must survive the next setup:\n%s", out)
	}
	var undone bytes.Buffer
	o.Out, o.Err = &undone, &undone
	undoInstallCount(o)
	if _, err := os.Stat(o.installCountPath()); !os.IsNotExist(err) || installcount.ID(o.StatePath()) != "" {
		t.Errorf("undo must never bring the count back: %v\n%s", err, undone.String())
	}
}
