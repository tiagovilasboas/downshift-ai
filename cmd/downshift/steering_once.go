// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// steeringSeenDir holds one empty marker per (harness, session) whose
// installed steering was already logged. A marker names a digest only: no
// session id, harness name or path is readable from it.
const steeringSeenDir = "fixed-context-seen"

// steeringSeenTTL bounds how long markers stay: older ones are pruned when a
// new session writes its own, so a session resumed after that logs again.
const steeringSeenTTL = 30 * 24 * time.Hour

// logInstalledSteeringOnce writes the added_fixed_context row for the steering
// block setup installed in harness's instructions file, and a sibling row (Part
// execwrap.PartListing) for what the harness lists up front of Downshift's own
// installed skills, agents and commands, at most once per (harness, session). The SessionStart hook and the shared hook runner both
// call it, so every harness whose payload carries a session id gets the row
// on its first event, and a SessionStart that fires again (resume, fork)
// logs nothing more; a rebuild after /clear or a compaction is charged by
// logFixedContextReload (steering_reload.go), which claims the same marker.
// No session id (an empty or malformed hash):
// nothing is logged, because a row that cannot be deduplicated would be
// counted on every firing. After the first call of a session it costs one
// stat. It fails open: any error logs nothing and never blocks the hook, and
// a row that could not be written leaves no marker behind.
func logInstalledSteeringOnce(harness, sessionHash string) {
	defer func() { _ = recover() }()
	if harness == "" || !telemetry.ValidSessionHash(sessionHash) {
		return
	}
	dir, err := paths.Join(steeringSeenDir)
	if err != nil {
		return
	}
	marker := steeringMarker(dir, harness, sessionHash)
	if _, err := os.Stat(marker); err == nil {
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	n := setup.InstalledSteeringBytes(home, harness)
	l := installedListingBytes(home, harness)
	if n+l <= 0 || !claimSteeringMarker(dir, marker) {
		return
	}
	// The exclusive claim keeps one row per session under a race; a failed
	// first append gives the claim back, so a later event of the session
	// retries. A listing row that fails after the steering row was written is
	// lost rather than letting a retry charge the steering twice.
	first := n > 0
	if first && appendAddedRow(execwrap.EntryAddedFixedContext, harness, sessionHash, n) != nil {
		_ = os.Remove(marker)
		return
	}
	if l > 0 && appendPartRow(execwrap.EntryAddedFixedContext, execwrap.PartListing, harness, sessionHash, l) != nil && !first {
		_ = os.Remove(marker)
	}
}

// installedListingBytes is what harness lists up front for Downshift's own
// installed skills, agents and commands (setup.InstalledListingBytes), or 0
// on a harness not known to list them (HookContextCaps.ListsSkillDescriptions).
func installedListingBytes(home, harness string) int {
	if caps, ok := core.CapsFor(harness); !ok || !caps.ListsSkillDescriptions {
		return 0
	}
	return setup.InstalledListingBytes(home, harness)
}

// steeringMarker is the marker path of one (harness, session).
func steeringMarker(dir, harness, sessionHash string) string {
	sum := sha256.Sum256([]byte("downshift-fixed-context-v1:" + harness + "\x00" + sessionHash))
	return filepath.Join(dir, hex.EncodeToString(sum[:16]))
}

// claimSteeringMarker creates the marker exclusively: true only for the one
// caller that created it, so two hooks of a session racing log one row.
func claimSteeringMarker(dir, marker string) bool {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false
	}
	f, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return false
	}
	_ = f.Close()
	pruneSteeringMarkers(dir, marker, time.Now())
	return true
}

// pruneSteeringMarkers removes markers older than steeringSeenTTL, keeping
// keep. It runs once per new session, never on the per-hook fast path.
func pruneSteeringMarkers(dir, keep string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		if p == keep || e.IsDir() {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > steeringSeenTTL {
			_ = os.Remove(p)
		}
	}
}
