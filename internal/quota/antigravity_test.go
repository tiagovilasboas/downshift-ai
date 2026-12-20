// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/routing/contract"
	"github.com/tiagovilasboas/downshift-ai/internal/routing/headroom"
)

func TestParseAntigravityUsageAndHeadroomReadings(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	raw := "Fetching usage...\n" +
		`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini","buckets":[{"id":"gemini-5h","window":"5h","remaining_fraction":0.15,"reset_time":"2026-12-15T16:00:00Z"},{"id":"gemini-weekly","window":"weekly","remaining_fraction":0.8416,"reset_time":"2026-12-21T11:51:06Z"}]},{"name":"Claude","buckets":[{"id":"claude-5h","window":"5h","remaining_fraction":1.0}]}]}}}` + "\n"

	s, err := ParseNative("antigravity-usage", []byte(raw), now, 5*time.Minute)
	if err != nil {
		t.Fatalf("ParseNative(antigravity-usage) failed: %v", err)
	}
	if s.Harness != "antigravity" || s.Source != "antigravity-usage" {
		t.Fatalf("metadata = (%q, %q), want (antigravity, antigravity-usage)", s.Harness, s.Source)
	}
	if len(s.Windows) != 3 {
		t.Fatalf("windows = %d, want 3", len(s.Windows))
	}
	if s.Windows[0].ID != "gemini-5h" || s.Windows[0].Scope != "harness" || math.Abs(*s.Windows[0].UsedPercent-85.0) > 1e-9 {
		t.Fatalf("window[0] = %+v", s.Windows[0])
	}
	if s.Windows[2].ID != "claude-5h" || *s.Windows[2].UsedPercent != 0 || math.Signbit(*s.Windows[2].UsedPercent) || !s.Windows[2].ResetsAt.IsZero() {
		t.Fatalf("window[2] = %+v, want 0 without -0 and zero ResetsAt", s.Windows[2])
	}

	readings := Readings(s, 5*time.Minute)
	if len(readings) != 2 {
		t.Fatalf("Readings() = %+v, want 2 readings", readings)
	}
	got := headroom.Assess([]contract.HarnessID{"antigravity"}, readings, now, headroom.DefaultCriticalThreshold)
	want := []headroom.Verdict{{Harness: "antigravity", Strain: headroom.StrainCritical, Window: contract.WindowShort, UsedPct: 85}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Assess() = %+v, want %+v", got, want)
	}

	ansiRaw := "\x1b[2mFetching usage...\x1b[0m\n\x1b[32m" +
		`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini","buckets":[{"id":"gemini-5h","remaining_fraction":0.25,"reset_time":"2026-12-15T16:00:00Z"}]}]}}}` +
		"\x1b[0m\n"
	sANSI, err := ParseNative("antigravity-usage", []byte(ansiRaw), now, 5*time.Minute)
	if err != nil || len(sANSI.Windows) != 1 || math.Abs(*sANSI.Windows[0].UsedPercent-75.0) > 1e-9 {
		t.Fatalf("ANSI usage parse failed: %+v %v", sANSI, err)
	}
}

func TestParseAntigravityUsageFailClosed(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"empty":             "",
		"non-success":       `{"status":"ERROR","command":{"name":"usage","data":{"groups":[{"name":"G","buckets":[{"id":"gemini-5h","remaining_fraction":0.5}]}]}}}`,
		"wrong command":     `{"status":"SUCCESS","command":{"name":"models","data":{"groups":[{"name":"G","buckets":[{"id":"gemini-5h","remaining_fraction":0.5}]}]}}}`,
		"no buckets":        `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"G","buckets":[]}]}}}`,
		"empty bucket id":   `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"G","buckets":[{"id":"","remaining_fraction":0.5}]}]}}}`,
		"duplicate bucket":  `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"G","buckets":[{"id":"gemini-5h","remaining_fraction":0.5},{"id":"gemini-5h","remaining_fraction":0.4}]}]}}}`,
		"missing fraction":  `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"G","buckets":[{"id":"gemini-5h"}]}]}}}`,
		"negative fraction": `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"G","buckets":[{"id":"gemini-5h","remaining_fraction":-0.1}]}]}}}`,
		"over-one fraction": `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"G","buckets":[{"id":"gemini-5h","remaining_fraction":1.1}]}]}}}`,
		"bad reset_time":    `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"G","buckets":[{"id":"gemini-5h","remaining_fraction":0.5,"reset_time":"not-rfc3339"}]}]}}}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if s, err := ParseNative("antigravity-usage", []byte(raw), now, 5*time.Minute); err == nil {
				t.Fatalf("accepted %+v, want error", s)
			}
		})
	}
}
