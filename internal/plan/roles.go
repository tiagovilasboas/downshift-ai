// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/routing/contract"
)

// Role values a part may name. The role is optional.
const (
	RolePlanner  = "planner"
	RoleExecutor = "executor"
	RoleVerifier = "verifier"
)

// executorsPerVerifier is the most executors of a wave one verifier covers.
const executorsPerVerifier = 4

// roleTier is the suggested tier of a part: planner and verifier get frontier,
// an executor keeps its agent's tier capped at mid. It is advice in the plan
// only: nothing here reaches the spawn hook or its guard.
func roleTier(role, agentTier string) string {
	switch {
	case role == RolePlanner || role == RoleVerifier:
		return string(contract.TierFrontier)
	case role == RoleExecutor && agentTier == string(contract.TierFrontier):
		return string(contract.TierMid)
	}
	return agentTier
}

// verifierCoverage warns about each wave with 2 or more executors that lacks
// verifiers: every executor needs a verifier depending on it, with at most
// executorsPerVerifier executors per verifier. It never adds or changes a part.
func verifierCoverage(parts []FilledPart) []string {
	waves := map[int][]string{}
	for _, p := range parts {
		if p.Role == RoleExecutor {
			waves[p.Wave] = append(waves[p.Wave], p.ID)
		}
	}
	var order []int
	for w, ids := range waves {
		if len(ids) > 1 {
			order = append(order, w)
		}
	}
	sort.Ints(order)
	var out []string
	for _, w := range order {
		ids := waves[w]
		covered, verifiers := map[string]bool{}, 0
		for _, p := range parts {
			if p.Role != RoleVerifier {
				continue
			}
			used := false
			for _, d := range p.DependsOn {
				if slices.Contains(ids, d) {
					covered[d], used = true, true
				}
			}
			if used {
				verifiers++
			}
		}
		missing := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return covered[id] })
		if len(missing) == 0 {
			if verifiers*executorsPerVerifier >= len(ids) {
				continue
			}
			missing = ids
		}
		out = append(out, fmt.Sprintf("wave %d: add a verifier (one per 2 to %d executors) that depends_on %s",
			w, executorsPerVerifier, strings.Join(missing, ", ")))
	}
	return out
}
