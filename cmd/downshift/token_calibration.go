// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/adapters/antigravity"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/claudecode"
	"github.com/tiagovilasboas/downshift-ai/internal/adapters/codex"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// tokenStepReaders maps HarnessCapabilities.ContextLogFormat to its token-step
// reader. Shared code switches on the format, never on a harness name.
var tokenStepReaders = map[string]func(string) []tokencalib.Step{
	"antigravity-jsonl": antigravity.ReadTokenSteps,
	"claude-jsonl":      claudecode.ReadTokenSteps,
	"codex-jsonl":       codex.ReadTokenSteps,
}

// The calibration reads at most this many recent sessions (main and subagent
// logs) in the fixed-context time budget.
const (
	calibSessions = 100
	calibDays     = tokencalib.WindowDays
)

// loadTokenCalibration reads the cached ratio. It never measures, so every
// surface (stats, report, session --panel) stays cheap; doctor and
// `stats --recalibrate` refresh it. AsOf is now, so every label and JSON view
// carries the ratio's age and says when it is stale.
func loadTokenCalibration() tokencalib.Calibration {
	p, err := paths.Join(tokencalib.FileName)
	if err != nil {
		return tokencalib.Calibration{}
	}
	c := tokencalib.Load(p)
	// An old cache has no model attribution. Restrict it to its own
	// log format and never apply it to a different client.
	if c.Profiles == nil && c.Source != "" {
		profiles := tokencalib.Profiles{}
		for _, h := range core.AllHarnessCaps() {
			if h.Caps.ContextLogFormat == c.Source {
				profiles[h.Harness] = map[string]tokencalib.Calibration{"": c}
			}
		}
		c.Profiles = &profiles
	}
	c.AsOf = time.Now().UTC()
	return c
}

// measureTokenCalibration reads the newest sessions of every harness whose log
// has a step reader and calibrates over all their steps: the ratio is the
// model's tokenizer, not the harness's.
func measureTokenCalibration(home string, now time.Time) tokencalib.Calibration {
	profiles := tokencalib.Profiles{}
	var steps []tokencalib.Step
	sessions := 0
	sources, roots := map[string]bool{}, map[string]bool{}
	deadline := now.Add(fixedContextBudget)
	remaining := len(tokenStepReaders)
	for _, h := range core.AllHarnessCaps() {
		read, ok := tokenStepReaders[h.Caps.ContextLogFormat]
		root := filepath.Join(home, filepath.FromSlash(h.Caps.ContextLogDir))
		if !ok || roots[root] {
			continue
		}
		roots[root] = true
		start := len(steps)
		budget := time.Now().Add(time.Until(deadline) / time.Duration(max(1, remaining)))
		remaining--
		fixedcontext.Collect(root, now.AddDate(0, 0, -calibDays), calibSessions, budget, func(p string) (fixedcontext.Session, bool) {
			got := read(p)
			steps = append(steps, got...)
			if len(got) > 0 {
				sessions++
			}
			sources[h.Caps.ContextLogFormat] = sources[h.Caps.ContextLogFormat] || len(got) > 0
			return fixedcontext.Session{}, len(got) > 0
		})
		profiles.Add(h.Harness, h.Caps.ContextLogFormat, steps[start:], now)
	}
	var names []string
	for s, ok := range sources {
		if ok {
			names = append(names, s)
		}
	}
	sort.Strings(names)
	c := tokencalib.Calibrate(steps, strings.Join(names, ","), now)
	c.Profiles = &profiles
	c.Sessions, c.WindowDays = sessions, calibDays
	return c
}

// refreshTokenCalibration measures and caches the ratio when force is set or
// the cache is stale, and returns the ratio in use either way.
func refreshTokenCalibration(home string, force bool) tokencalib.Calibration {
	cached := loadTokenCalibration()
	now := time.Now().UTC()
	if !force && !cached.Stale(now) || home == "" {
		return cached
	}
	c := measureTokenCalibration(home, now)
	if p, err := paths.Join(tokencalib.FileName); err == nil {
		_ = tokencalib.Save(p, c)
	}
	return c
}

// tokenCalibrationText is the doctor row and the `stats --recalibrate` line.
func tokenCalibrationText(c tokencalib.Calibration) string {
	if c.Calibrated() {
		return fmt.Sprintf("tool output averages %.1f bytes per token over %d steps in your sessions (was assumed %g); measured %s, measured again after 7 days",
			c.BytesPerToken, c.Steps, tokencalib.Fallback, c.At.Format("2006-01-02"))
	}
	return fmt.Sprintf("not calibrated: %d usable steps in your recent sessions (needs %d, ratio within %g-%g); token estimates use saved bytes / %g until it is measured again, after a day",
		c.Steps, tokencalib.MinSteps, tokencalib.MinRatio, tokencalib.MaxRatio, tokencalib.Fallback)
}

// checkTokenCalibration adds the information-only "token ratio" row.
func checkTokenCalibration(rep *doctorReport, env doctorEnv) {
	if env.Home == "" {
		return
	}
	rep.add(doctorCheck{ID: "token ratio", Status: doctorOK, Detail: tokenCalibrationText(refreshTokenCalibration(env.Home, false))})
}
