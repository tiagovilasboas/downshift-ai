// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A model with an inherited tier names the model it took the tier from, in
// `models available` and in doctor's session list row.
func TestAvailableAndDoctorShowAnInheritedTier(t *testing.T) {
	dir := availableState(t)
	cache := `{"version":1,"harnesses":{"cursor":{"fetched_at":"` + time.Now().UTC().Format(time.RFC3339) + `",` +
		`"ordered":["alpha-1","beta-2"],` +
		`"model_metadata":[{"id":"alpha-1","tier":"small"},{"id":"beta-2","tier":"frontier"}],` +
		`"inherited":[{"id":"beta-2","from":"beta-1","via":"successor"}]}}}`
	writeFile(t, filepath.Join(dir, "discovered.json"), cache)

	code, out, _ := runAvailable(t, "--harness", "cursor")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var beta, alpha string
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.Contains(line, "beta-2"):
			beta = line
		case strings.Contains(line, "alpha-1"):
			alpha = line
		}
	}
	if !strings.Contains(beta, "frontier") || !strings.Contains(beta, "[tier of beta-1: successor, not in the catalog]") {
		t.Errorf("beta-2 line = %q", beta)
	}
	if strings.Contains(alpha, "tier of") {
		t.Errorf("alpha-1 has its own tier: %q", alpha)
	}

	if got := inheritedNote("cursor"); !strings.Contains(got, "1 with a tier inherited") {
		t.Errorf("doctor note = %q", got)
	}
	if got := inheritedNote("codex"); got != "" {
		t.Errorf("a harness with no inheritance gets no note, got %q", got)
	}
}
