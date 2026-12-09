// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tokencalib

import (
	"path/filepath"
	"testing"
	"time"
)

func clean(bytes, tokens int64) Step { return Step{ToolBytes: bytes, Tokens: tokens} }

func TestUsable(t *testing.T) {
	tests := []struct {
		name string
		s    Step
		want bool
	}{
		{"clean", clean(8000, 4000), true},
		{"minimum bytes", clean(MinStepBytes, 2000), true},
		{"small", clean(MinStepBytes-1, 2000), false},
		{"no growth", clean(8000, 0), false},
		{"user text", Step{ToolBytes: 8000, Tokens: 4000, UserText: true}, false},
		{"attachment", Step{ToolBytes: 8000, Tokens: 4000, Attachment: true}, false},
		{"compact boundary", Step{ToolBytes: 8000, Tokens: 4000, Compact: true}, false},
		{"image", Step{ToolBytes: 8000, Tokens: 4000, Image: true}, false},
		{"off chain", Step{ToolBytes: 8000, Tokens: 4000, OffChain: true}, false},
	}
	for _, tc := range tests {
		if got := tc.s.Usable(); got != tc.want {
			t.Errorf("%s: Usable = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// steps is n clean steps at ratio r, plus dirty ones that would pull it away.
func steps(n int, r float64) []Step {
	var out []Step
	for i := 0; i < n; i++ {
		out = append(out, clean(int64(r*10000), 10000))
	}
	return append(out, Step{ToolBytes: 90000, Tokens: 1000, UserText: true}, Step{ToolBytes: 90000, Tokens: 1000, Attachment: true})
}

func TestCalibrate(t *testing.T) {
	at := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	mixed := append(steps(15, 2.0), steps(16, 2.4)...)
	tests := []struct {
		name  string
		in    []Step
		ratio float64
		steps int
		ok    bool
	}{
		{"calibrates", steps(MinSteps, 2.2), 2.2, MinSteps, true},
		{"median of mixed", mixed, 2.4, 31, true},
		{"median of even", append(steps(15, 2.0), steps(15, 3.0)...), 2.5, 30, true},
		{"too few steps", steps(MinSteps-1, 2.2), 0, MinSteps - 1, false},
		{"below band", steps(MinSteps, 1.4), 0, MinSteps, false},
		{"above band", steps(MinSteps, 6.5), 0, MinSteps, false},
		{"band edge low", steps(MinSteps, MinRatio), MinRatio, MinSteps, true},
		{"band edge high", steps(MinSteps, MaxRatio), MaxRatio, MinSteps, true},
		{"none", nil, 0, 0, false},
	}
	for _, tc := range tests {
		c := Calibrate(tc.in, "claude-jsonl", at)
		if c.BytesPerToken != tc.ratio || c.Steps != tc.steps || c.Calibrated() != tc.ok || !c.At.Equal(at) {
			t.Errorf("%s: got %+v calibrated=%v", tc.name, c, c.Calibrated())
		}
	}
}

func TestRatioTokensLabel(t *testing.T) {
	none := Calibration{}
	if none.Ratio() != Fallback || none.Tokens(4003) != 1000 || none.Tokens(-4003) != -1000 {
		t.Fatalf("fallback must be bytes / 4: %v %d", none.Ratio(), none.Tokens(4003))
	}
	if got := none.Label(); got != "estimate: saved bytes / 4, not calibrated" {
		t.Fatalf("label %q", got)
	}
	c := Calibration{BytesPerToken: 2.2, Steps: 412, Source: "claude-jsonl"}
	if c.Tokens(2200) != 1000 {
		t.Fatalf("tokens %d", c.Tokens(2200))
	}
	if got := c.Label(); got != "calibrated: 2.2 bytes/token on 412 of your steps" {
		t.Fatalf("label %q", got)
	}
	if v := c.View(); !v.Calibrated || v.BytesPerToken != 2.2 || v.Steps != 412 || v.Source != "claude-jsonl" {
		t.Fatalf("view %+v", v)
	}
	if v := none.View(); v.Calibrated || v.BytesPerToken != Fallback || v.Source != "assumed" {
		t.Fatalf("fallback view %+v", v)
	}
}

func TestStaleAndCache(t *testing.T) {
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	ok := Calibration{BytesPerToken: 2.2, Steps: MinSteps}
	for _, tc := range []struct {
		name string
		c    Calibration
		age  time.Duration
		want bool
	}{
		{"never measured", Calibration{}, 0, true},
		{"calibrated, a day old", ok, 25 * time.Hour, false},
		{"calibrated, past a week", ok, MaxAge + time.Hour, true},
		{"not calibrated, an hour old", Calibration{Steps: 3}, time.Hour, false},
		{"not calibrated, past a day", Calibration{Steps: 3}, MaxAgeUncalibrated + time.Hour, true},
	} {
		if tc.age > 0 {
			tc.c.At = now.Add(-tc.age)
		}
		if got := tc.c.Stale(now); got != tc.want {
			t.Errorf("%s: Stale = %v, want %v", tc.name, got, tc.want)
		}
	}
	path := filepath.Join(t.TempDir(), "state", FileName)
	if got := Load(path); got.Calibrated() || !got.At.IsZero() {
		t.Fatalf("missing file: %+v", got)
	}
	c := Calibration{BytesPerToken: 2.25, Steps: 40, Source: "claude-jsonl", At: now}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != c {
		t.Fatalf("round trip: %+v", got)
	}
}
