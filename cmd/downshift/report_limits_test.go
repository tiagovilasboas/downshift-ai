// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStatuslineFeedsLimitDraw(t *testing.T) {
	t.Setenv("DOWNSHIFT_QUOTA_FILE", filepath.Join(t.TempDir(), "quota.json"))
	for _, used := range []string{"10", "14"} {
		in := `{"session_id":"sess-1","rate_limits":{"seven_day":{"used_percentage":` + used + `,"resets_at":4102444800}}}`
		statuslineQuota([]byte(in))
	}
	r := buildLimitDraw(time.Now())
	var out bytes.Buffer
	printLimitDraw(&out, r, false)
	for _, want := range []string{"claude-code weekly: 4 points drawn, now 14% used", "approximate", "No limit reading: ", "codex"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q in:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "sess-1") || strings.Contains(out.String(), "unknown session") {
		t.Fatalf("session must be hashed and attributed:\n%s", out.String())
	}
}
