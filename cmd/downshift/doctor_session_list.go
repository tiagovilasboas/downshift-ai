// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/discovery"
)

// The doctor `session list` row: where the model list of a harness comes from.

func checkSessionList(add func(id, status, detail, fix string), env doctorEnv, nc core.NamedCaps) {
	h, now := nc.Harness, env.Now()
	if s, present := core.LoadNativeSession(h, now); present {
		if s.Known {
			add("session list", doctorOK, fmt.Sprintf("native export (%d models)", len(s.IDs)), "")
		} else {
			add("session list", doctorWarn, "native export is set but unreadable; rewrites are held",
				"check "+nc.Caps.NativeSessionEnv+" points at a complete export file")
		}
		return
	}
	if s := core.LoadDiscoveredSession(h, now); s.Known {
		add("session list", doctorOK, fmt.Sprintf("discovered (%d models%s)", len(s.IDs), inheritedNote(h)), "")
		return
	}
	if s := core.LoadUserSession(h); s.Known {
		add("session list", doctorOK, fmt.Sprintf("file (%d models)", len(s.IDs)), "")
		return
	}
	// A harness that accepts the catalog stand-in (Claude Code on a
	// subscription cannot be listed) still rewrites; discovery only upgrades it.
	if nc.Caps.SessionFromCatalog {
		add("session list", doctorOK, "none cached: the catalog stand-in is used; `models discover` gives a detected list", "")
		return
	}
	// No fixed list is ever configured: a harness with a listing source is
	// discovered; one without gets its list from the session payload only.
	for _, src := range discovery.Defaults() {
		if src.Harness() == h {
			add("session list", doctorWarn, "none: no discovery cache yet; rewrites are held", "downshift models discover --harness="+h)
			return
		}
	}
	add("session list", doctorOK, "from the session payload only (no listing source); rewrites are held until it sends one", "")
}

// inheritedNote counts the discovered models that took their tier from a model
// they succeed, so doctor shows routing reaches models the catalog lacks.
func inheritedNote(harness string) string {
	path, err := discovery.Path()
	if err != nil {
		return ""
	}
	e, _ := discovery.ReadEntry(path, harness, time.Now())
	n := len(e.Inherited)
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(", %d with a tier inherited from the model they succeed; see `models available`", n)
}
