// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// `models available` names the user's only filter and the offered models it
// keeps routing away from; with nothing kept it says routing holds.
func TestAvailableNamesTheOnlyFilter(t *testing.T) {
	dir := availableState(t)
	cache := `{"version":1,"harnesses":{"cursor":{"fetched_at":"` + time.Now().UTC().Format(time.RFC3339) + `",` +
		`"ordered":["alpha-1","beta-2"]}}}`
	writeFile(t, filepath.Join(dir, "discovered.json"), cache)

	writeFile(t, filepath.Join(dir, "session-models.json"), `{"only":{"cursor":["beta-*"]}}`)
	_, out, _ := runAvailable(t, "--harness", "cursor")
	if strings.Contains(out, "  alpha-1 ") || !strings.Contains(out, "beta-2") {
		t.Fatalf("kept list wrong:\n%s", out)
	}
	if !strings.Contains(out, "only.cursor in session-models.json: beta-*") || !strings.Contains(out, "not routed to: alpha-1") {
		t.Fatalf("missing only note:\n%s", out)
	}

	writeFile(t, filepath.Join(dir, "session-models.json"), `{"only":{"cursor":["gamma"]}}`)
	_, out, _ = runAvailable(t, "--harness", "cursor")
	if !strings.Contains(out, "no offered model matches only.cursor") {
		t.Fatalf("missing hold line:\n%s", out)
	}
}
