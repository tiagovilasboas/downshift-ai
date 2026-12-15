// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package tokencalib measures how many bytes of tool output make one input
// token in the user's own sessions, so token estimates use that ratio instead
// of a fixed one. It holds numbers only: no text, path or prompt.
package tokencalib

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// The rules a calibration must meet. A step below MinStepBytes is dominated by
// per-turn overhead; a ratio outside [MinRatio, MaxRatio] or a sample below
// MinSteps is not trusted, and Fallback is used instead.
const (
	MinStepBytes = 4096
	MinSteps     = 30
	MinRatio     = 1.5
	MaxRatio     = 6.0
	Fallback     = 4.0
	MaxAge       = 7 * 24 * time.Hour
	// MaxAgeUncalibrated is how long a measurement that did not calibrate is
	// kept, so a deadline cut does not leave the user on Fallback for a week.
	MaxAgeUncalibrated = 24 * time.Hour
)

// Step is what was added between two consecutive API turns of one chain: the
// UTF-8 byte length of the tool results and the input tokens they cost
// (input side of turn i+1 minus input side and output of turn i). The flags
// mark anything else that reached the model in between; such a step is not
// clean and never votes.
type Step struct {
	Model      string
	ToolBytes  int64
	Tokens     int64
	UserText   bool
	Attachment bool
	Compact    bool
	Image      bool
	OffChain   bool
}

// Usable says whether s may vote: only tool results added, enough of them,
// and a positive token growth.
func (s Step) Usable() bool {
	clean := !s.UserText && !s.Attachment && !s.Compact && !s.Image && !s.OffChain
	return clean && s.ToolBytes >= MinStepBytes && s.Tokens > 0
}

// Calibration is the measured ratio, the usable steps behind it, the log
// format it came from and when it was measured. BytesPerToken is 0 when the
// steps did not calibrate. Sessions and WindowDays describe the sample (the
// session logs that gave steps, and how many days back they were read); a
// cache written before they existed has zero. AsOf is the clock a surface
// reads the cache at (set when it is loaded, never stored): with it, Label
// and View carry the ratio's age and whether it is stale.
type Calibration struct {
	Profiles      *Profiles `json:"profiles,omitempty"`
	BytesPerToken float64   `json:"bytes_per_token"`
	Steps         int       `json:"steps"`
	Sessions      int       `json:"sessions,omitempty"`
	WindowDays    int       `json:"window_days,omitempty"`
	Source        string    `json:"source,omitempty"`
	At            time.Time `json:"at"`
	AsOf          time.Time `json:"-"`
}

// Calibrate is the median bytes per token over the usable steps. It is valid
// only with at least MinSteps steps and a median inside [MinRatio, MaxRatio].
func Calibrate(steps []Step, source string, at time.Time) Calibration {
	var ratios []float64
	for _, s := range steps {
		if s.Usable() {
			ratios = append(ratios, float64(s.ToolBytes)/float64(s.Tokens))
		}
	}
	c := Calibration{Steps: len(ratios), Source: source, At: at}
	if len(ratios) < MinSteps {
		return c
	}
	if m := median(ratios); m >= MinRatio && m <= MaxRatio {
		c.BytesPerToken = m
	}
	return c
}

func median(v []float64) float64 {
	sort.Float64s(v)
	n := len(v)
	if n%2 == 1 {
		return v[n/2]
	}
	return (v[n/2-1] + v[n/2]) / 2
}

// Calibrated reports whether c meets the sample and band rules.
func (c Calibration) Calibrated() bool {
	return c.Steps >= MinSteps && c.BytesPerToken >= MinRatio && c.BytesPerToken <= MaxRatio
}

// Stale reports whether c should be measured again: never measured, older
// than MaxAge, or not calibrated and older than MaxAgeUncalibrated.
func (c Calibration) Stale(now time.Time) bool {
	maxAge := MaxAge
	if !c.Calibrated() {
		maxAge = MaxAgeUncalibrated
	}
	return c.At.IsZero() || now.Sub(c.At) > maxAge
}

// Ratio is the bytes per token to divide by: the calibrated one, else Fallback.
func (c Calibration) Ratio() float64 {
	if c.Calibrated() {
		return c.BytesPerToken
	}
	return Fallback
}

// Tokens estimates the tokens of n bytes: rounded with a calibrated ratio,
// and exactly the integer n / 4 of before with the fallback.
func (c Calibration) Tokens(n int64) int64 {
	if !c.Calibrated() {
		return n / int64(Fallback)
	}
	return int64(math.Round(float64(n) / c.BytesPerToken))
}

// Label names the ratio a token figure used, e.g. "calibrated: 2.2
// bytes/token on 412 of your steps" or "estimate: saved bytes / 4, not
// calibrated".
func (c Calibration) Label() string {
	if c.Profiles != nil {
		return "estimate by harness and model; fallback 4 bytes/token"
	}
	if c.Calibrated() {
		return fmt.Sprintf("calibrated: %.1f bytes/token on %d of your steps%s", c.BytesPerToken, c.Steps, c.agePhrase())
	}
	return fmt.Sprintf("estimate: saved bytes / %g, not calibrated", Fallback)
}

// View is the ratio as surfaces print it in JSON. The sample and age fields
// are set only for a calibrated ratio: MeasuredAt (RFC 3339), and with a
// clock (AsOf) AgeDays and Freshness ("fresh", or "stale" past StaleAfter).
type View struct {
	BytesPerToken float64 `json:"bytes_per_token"`
	Calibrated    bool    `json:"calibrated"`
	Steps         int     `json:"steps,omitempty"`
	Sessions      int     `json:"sessions,omitempty"`
	WindowDays    int     `json:"window_days,omitempty"`
	Source        string  `json:"source"`
	MeasuredAt    string  `json:"measured_at,omitempty"`
	AgeDays       *int    `json:"age_days,omitempty"`
	Freshness     string  `json:"freshness,omitempty"`
}

// View is c as JSON fields: the ratio used, whether it is calibrated, its
// source ("assumed" when it is the fallback), its sample and its age.
func (c Calibration) View() View {
	if !c.Calibrated() {
		return View{BytesPerToken: Fallback, Source: "assumed"}
	}
	v := View{BytesPerToken: c.BytesPerToken, Calibrated: true, Steps: c.Steps, Sessions: c.Sessions,
		WindowDays: c.WindowDays, Source: c.Source}
	if !c.At.IsZero() {
		v.MeasuredAt = c.At.UTC().Format(time.RFC3339)
	}
	if days, ok := c.AgeDays(); ok {
		v.AgeDays, v.Freshness = &days, FreshnessFresh
		if c.StaleRatio() {
			v.Freshness = FreshnessStale
		}
	}
	return v
}
