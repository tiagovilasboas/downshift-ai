// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestGhJSONUse(t *testing.T) {
	for command, want := range map[string]string{
		"gh pr list --json number,title":                       GhJSONRaw,
		"/opt/homebrew/bin/gh pr view 1 --json=body":           GhJSONRaw,
		"cd /w && gh pr list --json number | head -5":          GhJSONRaw,
		"gh pr list --json number 2>/dev/null || true":         GhJSONRaw,
		"gh pr list --json a --jq '.[]'; gh run list --json b": GhJSONRaw,
		"gh pr list --json number --jq '.[] | .number'":        GhJSONFiltered,
		"gh pr list --json number -q .":                        GhJSONFiltered,
		"gh pr list --json number --template '{{.}}'":          GhJSONFiltered,
		"gh pr list --json number | jq length":                 GhJSONFiltered,
		"gh pr list --json number | python3 -c 'import sys'":   GhJSONFiltered,
		"gh pr list --json number > /tmp/x.json":               GhJSONFiltered,
		"GH_HOST=x gh pr list --json number":                   GhJSONRaw,
		"gh pr list":                                           "",
		"echo 'gh pr list --json number'":                      "",
		"npm ls --json":                                        "",
		"":                                                     "",
		"cat > n.md <<'E'\ngh pr list --json number\nE":        "",
		"gh pr list --json number |":                           GhJSONRaw,
	} {
		if got := GhJSONUse(command); got != want {
			t.Errorf("GhJSONUse(%q) = %q, want %q", command, got, want)
		}
	}
}
