// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/desktopview"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
)

// desktopDeltaEnv turns the agent-desktop delta off when set to 0; the
// compact view itself stays on (it is lossless).
const desktopDeltaEnv = "DOWNSHIFT_DESKTOP_DELTA"

// desktopStep is the execwrap Desktop step for one run: a repeat read of the
// same window is printed as the delta from the view of the previous read
// (internal/desktopview). The scope is the hook's session when there is one,
// else the one session the environment names (a direct call from an agent's
// shell). A call with neither is scoped to its working directory, so every
// harness gets the delta. The environment only scopes the delta here: the exec
// log still counts the call as direct, with no session. It is
// nil, and every read is the whole view, for any other family, with the env
// switch off, or when the state directory cannot be resolved.
func desktopStep(session string, argv []string) func([]byte) []byte {
	if os.Getenv(desktopDeltaEnv) == "0" || execwrap.FamilyOf(argv) != execwrap.FamilyAgentDesktop {
		return nil
	}
	if session == "" {
		session, _ = envSessionHash(os.Getenv) // two sessions there name none
	}
	// A delta says "no change" against a view the agent read; once the context
	// was compacted or cleared that view is gone, so the scope starts over.
	rebuilt := postrun.ContextScope(session)
	if session == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil
		}
		session, rebuilt = "direct:"+wd, postrun.AnyContextScope()
	}
	key := execwrap.DesktopScope(session+rebuilt, argv)
	if key == "" {
		return nil
	}
	store, err := desktopview.Default()
	if err != nil {
		return nil
	}
	return func(view []byte) []byte { return store.Apply(key, view) }
}
