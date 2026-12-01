// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/routing/contract"
	"github.com/tiagovilasboas/downshift-ai/internal/routing/policy"
)

// The file `policy init` writes for several harnesses must load: it holds one
// explore profile per harness, and a refused file makes every spawn in the
// project keep its model.
func TestPolicyInitDocumentForSeveralHarnessesLoads(t *testing.T) {
	doc, _ := PolicyInitDocumentFor([]SmallTarget{
		{Harness: "claude-code", Model: "small-a", Source: "catalog"},
		{Harness: "opencode", Model: "small-b", Source: "catalog"},
	}, false)
	path := policy.ProjectPath(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := policy.Load(policy.Locations{Project: path})
	if err != nil {
		t.Fatalf("policy init output refused: %v\n%s", err, doc)
	}
	for _, h := range []string{"claude-code", "opencode"} {
		if _, ok := p.ProfileFor(ExploreProfile, contract.HarnessID(h)); !ok {
			t.Errorf("no %s profile for %s", ExploreProfile, h)
		}
	}
}
