// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

import "strings"

// sameProvider keeps the candidates that share the spawn's own "provider/"
// prefix: a harness that lists several providers ("opencode/…",
// "github-copilot/…") bills each to its own account, so a tier choice never
// moves a spawn onto another one. An id without a prefix filters nothing.
func sameProvider(d Decision, session SessionList) SessionList {
	current := d.Baseline.RequestedID
	if current == "" || current == inheritID {
		current = d.Baseline.CurrentModel.ID
	}
	provider, _, ok := strings.Cut(current, "/")
	if !ok {
		return session
	}
	ids := make([]string, 0, len(session.IDs))
	for _, id := range session.IDs {
		if strings.HasPrefix(id, provider+"/") {
			ids = append(ids, id)
		}
	}
	session.IDs = ids
	return session
}
