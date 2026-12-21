// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/routing/contract"
	"github.com/tiagovilasboas/downshift-ai/internal/routing/headroom"
)

func TestParseAntigravityUsageAndHeadroomReadings(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir()) // the parser reads the catalog; never the real user override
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
	// The untouched 0% Claude bucket has no reset_time; it is kept for its own
	// models at 0% for the snapshot's lifetime instead of leaving them uncovered.
	if len(s.Windows) != 3 || s.Windows[2].ID != "claude-5h" || !s.Windows[2].ResetsAt.Equal(s.ExpiresAt) {
		t.Fatalf("windows = %+v, want gemini-5h, gemini-weekly and claude-5h until expiry", s.Windows)
	}
	if got := s.Evaluate("antigravity", "claude-sonnet-5-5", now); got != Available {
		t.Fatalf("Claude model under an untouched pool = %q, want %q", got, Available)
	}
	if s.Windows[0].ID != "gemini-5h" || s.Windows[0].Scope != "models" || math.Abs(*s.Windows[0].UsedPercent-85.0) > 1e-9 {
		t.Fatalf("window[0] = %+v", s.Windows[0])
	}
	if got := s.Evaluate("antigravity", "gemini-4-neon", now); got != Available {
		t.Fatalf("Evaluate() = %q, want %q", got, Available)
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

	// A partially used bucket without reset_time stays kept and fail-closed Unknown.
	usedNoReset := `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini","buckets":[{"id":"gemini-5h","remaining_fraction":0.5,"reset_time":"2026-12-15T16:00:00Z"}]},{"name":"Claude","buckets":[{"id":"3p-5h","remaining_fraction":0.8}]}]}}}`
	sUsed, err := ParseNative("antigravity-usage", []byte(usedNoReset), now, 5*time.Minute)
	if err != nil || len(sUsed.Windows) != 2 || sUsed.Evaluate("antigravity", "claude-sonnet-5-5", now) != Unknown {
		t.Fatalf("used bucket without reset_time: snap=%+v err=%v status=%v, want 2 windows and Unknown", sUsed, err, sUsed.Evaluate("antigravity", "claude-sonnet-5-5", now))
	}
	// ...and holds only the models of its own pool.
	if got := sUsed.Evaluate("antigravity", "gemini-4-neon", now); got != Available {
		t.Fatalf("Gemini model under an unknown Claude pool = %q, want %q", got, Available)
	}

	// When no bucket has reset_time, keep all buckets and stay Unknown.
	allNoReset := `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Claude","buckets":[{"id":"3p-5h","remaining_fraction":1.0}]}]}}}`
	sNone, err := ParseNative("antigravity-usage", []byte(allNoReset), now, 5*time.Minute)
	if err != nil || len(sNone.Windows) != 1 || *sNone.Windows[0].UsedPercent != 0 || math.Signbit(*sNone.Windows[0].UsedPercent) || sNone.Evaluate("antigravity", "claude-sonnet-5-5", now) != Unknown {
		t.Fatalf("all-no-reset parse: snap=%+v err=%v", sNone, err)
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
	t.Setenv(paths.EnvStateDir, t.TempDir())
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
